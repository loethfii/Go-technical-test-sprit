package tests

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"ariga.io/atlas/sql/migrate"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"user-management-go/ent"
	"user-management-go/ent/user"
	"user-management-go/handlers"
	"user-management-go/routes"
	"user-management-go/services"
)

type apiResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   struct {
		Code string `json:"code"`
	} `json:"error"`
	Meta struct {
		Total int `json:"total"`
	} `json:"meta"`
}

func integrationClient(t *testing.T) *ent.Client {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("Set TEST_DATABASE_URL to a disposable PostgreSQL database named meeting_room_api_test")
	}
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL")
	}
	if strings.TrimPrefix(parsed.Path, "/") != "meeting_room_api_test" {
		t.Fatal("Refusing to use a database not named meeting_room_api_test")
	}
	ctx := context.Background()
	base, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("open test database")
	}
	t.Cleanup(func() { base.Close() })
	if err := base.PingContext(ctx); err != nil {
		t.Fatal("cannot connect to test database")
	}
	schemaName := "api_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := base.ExecContext(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := base.ExecContext(ctx, "DROP SCHEMA "+schemaName+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	query := parsed.Query()
	query.Set("search_path", schemaName+",public")
	parsed.RawQuery = query.Encode()
	db, err := sql.Open("pgx", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	dir, err := migrate.NewLocalDir(filepath.Join("..", "ent", "migrate", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate.Validate(dir); err != nil {
		t.Fatal(err)
	}
	files, err := dir.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		statements, err := file.Stmts()
		if err != nil {
			t.Fatal(err)
		}
		for _, statement := range statements {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				t.Fatalf("test migration failed: %v", err)
			}
		}
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", db)))
	t.Cleanup(func() { client.Close() })
	return client
}

func TestCRUDAndAuthorization(t *testing.T) {
	client := integrationClient(t)
	ctx := context.Background()
	var err error
	config := services.AuthConfig{Secret: []byte("integration-test-secret-at-least-32-bytes"), TTL: time.Hour, Issuer: "test"}
	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler, BodyLimit: 1024 * 1024})
	routes.SetupRoutes(app, client, config)
	request := func(method, path, token string, body any, expected int) apiResponse {
		t.Helper()
		var raw []byte
		if body != nil {
			raw, err = json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(raw))
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		response, err := app.Test(req, 10000)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		contents, _ := io.ReadAll(response.Body)
		if response.StatusCode != expected {
			t.Fatalf("%s %s: expected %d, got %d: %s", method, path, expected, response.StatusCode, contents)
		}
		if bytes.Contains(contents, []byte("password_hash")) || bytes.Contains(contents, []byte("$2a$")) {
			t.Fatal("password hash leaked in response")
		}
		var result apiResponse
		if expected != 204 {
			if err := json.Unmarshal(contents, &result); err != nil {
				t.Fatalf("invalid response: %s", contents)
			}
		}
		return result
	}
	object := func(response apiResponse) map[string]any {
		t.Helper()
		var value map[string]any
		if err := json.Unmarshal(response.Data, &value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	id := func(response apiResponse) string { return object(response)["id"].(string) }
	register := func(email string) (string, string) {
		response := object(request("POST", "/auth/register", "", map[string]any{"full_name": "Test User", "email": email, "password": "TestPass123!"}, 201))
		account := response["user"].(map[string]any)
		if account["role"] != "USER" {
			t.Fatal("registration escalated role")
		}
		return response["access_token"].(string), account["id"].(string)
	}
	token, owner := register("Owner@Example.com")
	otherToken, other := register("other@example.com")
	request("POST", "/auth/register", "", map[string]any{"full_name": "Escalate", "email": "x@example.com", "password": "TestPass123!", "role": "ADMIN"}, 400)
	request("POST", "/auth/login", "", map[string]any{"email": "owner@example.com", "password": "wrongpass"}, 401)
	logged := object(request("POST", "/auth/login", "", map[string]any{"email": "OWNER@example.com", "password": "TestPass123!"}, 200))
	token = logged["access_token"].(string)
	request("POST", "/auth/register", "", map[string]any{"full_name": "Duplicate", "email": "owner@example.com", "password": "TestPass123!"}, 409)
	hash, _ := services.HashPassword("AdminPass123!")
	admin, err := client.User.Create().SetFullName("Admin").SetEmail("admin@example.com").SetPasswordHash(hash).SetRole(user.RoleADMIN).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	adminResult := object(request("POST", "/auth/login", "", map[string]any{"email": "admin@example.com", "password": "AdminPass123!"}, 200))
	adminToken := adminResult["access_token"].(string)
	request("GET", "/rooms", "", nil, 401)
	request("GET", "/rooms", "invalid", nil, 401)
	request("GET", "/auth/me", token, nil, 200)
	request("GET", "/users", token, nil, 403)
	request("GET", "/users/"+other, token, nil, 404)
	request("PATCH", "/users/"+owner, token, map[string]any{"role": "ADMIN"}, 403)
	request("PATCH", "/users/"+owner, token, map[string]any{"is_active": false}, 403)
	request("PATCH", "/users/"+owner, token, map[string]any{"full_name": "Updated Owner"}, 200)
	request("PATCH", "/users/"+owner, token, map[string]any{"password_hash": "plaintext"}, 400)
	request("POST", "/rooms", token, map[string]any{"code": "X", "name": "X", "location": "X", "capacity": 1}, 403)
	roomID := id(request("POST", "/rooms", adminToken, map[string]any{"code": "ROOM-A", "name": "Room A", "location": "Floor 1", "capacity": 8}, 201))
	request("POST", "/rooms", adminToken, map[string]any{"code": "BAD", "name": "Bad", "location": "Floor 1", "capacity": 0}, 400)
	request("PATCH", "/rooms/"+roomID, adminToken, map[string]any{"description": "Temporary"}, 200)
	cleared := object(request("PATCH", "/rooms/"+roomID, adminToken, map[string]any{"description": nil}, 200))
	if cleared["description"] != nil {
		t.Fatal("nullable field was not cleared")
	}
	request("PATCH", "/rooms/"+roomID, adminToken, map[string]any{"name": nil}, 400)
	request("GET", "/rooms/not-a-uuid", token, nil, 400)
	request("GET", "/rooms?limit=999", token, nil, 400)
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	end := start.Add(time.Hour)
	seriesBody := map[string]any{"room_id": roomID, "user_id": owner, "title": "Weekly", "starts_at": start.Add(30 * 24 * time.Hour), "duration_minutes": 60, "recurrence_rule": "FREQ=WEEKLY;COUNT=2"}
	seriesID := id(request("POST", "/booking-series", token, seriesBody, 201))
	request("GET", "/booking-series/"+seriesID, otherToken, nil, 404)
	request("PATCH", "/booking-series/"+seriesID, token, map[string]any{"user_id": other}, 403)
	request("PATCH", "/booking-series/"+seriesID, token, map[string]any{"title": "Edited series"}, 200)
	bookingBody := func(at time.Time) map[string]any {
		return map[string]any{"room_id": roomID, "user_id": owner, "title": "Meeting", "starts_at": at, "ends_at": at.Add(time.Hour), "check_in_deadline_at": at.Add(10 * time.Minute)}
	}
	bookingID := id(request("POST", "/bookings", token, bookingBody(start), 201))
	request("POST", "/bookings", token, bookingBody(start), 409)
	request("POST", "/bookings", otherToken, bookingBody(end.Add(time.Hour)), 403)
	request("GET", "/bookings/"+bookingID, otherToken, nil, 404)
	request("PATCH", "/bookings/"+bookingID, otherToken, map[string]any{"title": "Hijacked"}, 404)
	request("DELETE", "/bookings/"+bookingID, otherToken, nil, 404)
	if result := request("GET", "/bookings", otherToken, nil, 200); result.Meta.Total != 0 {
		t.Fatal("list leaked another user's booking")
	}
	request("PATCH", "/bookings/"+bookingID, token, map[string]any{"user_id": other}, 403)
	request("PATCH", "/bookings/"+bookingID, token, map[string]any{"title": "Edited meeting"}, 200)
	request("PATCH", "/bookings/"+bookingID, token, map[string]any{"ends_at": start.Add(-time.Minute)}, 400)
	adjacentID := id(request("POST", "/bookings", token, bookingBody(end), 201))
	// Two concurrent overlapping requests must never both succeed.
	at := end.Add(3 * time.Hour)
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			raw, _ := json.Marshal(bookingBody(at))
			req := httptest.NewRequest("POST", "/api/v1/bookings", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			res, e := app.Test(req, 10000)
			if e != nil {
				codes <- 0
				return
			}
			defer res.Body.Close()
			codes <- res.StatusCode
		}()
	}
	wg.Wait()
	close(codes)
	successes, conflicts := 0, 0
	for code := range codes {
		if code == 201 {
			successes++
		}
		if code == 409 {
			conflicts++
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent conflict protection: success=%d conflict=%d", successes, conflicts)
	}
	historyBody := map[string]any{"booking_id": bookingID, "event_type": "CREATED", "after_data": map[string]any{"title": "Meeting"}}
	request("POST", "/booking-histories", token, historyBody, 403)
	historyID := id(request("POST", "/booking-histories", adminToken, historyBody, 201))
	request("GET", "/booking-histories/"+historyID, token, nil, 200)
	request("GET", "/booking-histories/"+historyID, otherToken, nil, 404)
	request("PATCH", "/booking-histories/"+historyID, adminToken, map[string]any{"reason": "Corrected note"}, 200)
	notificationBody := map[string]any{"booking_id": bookingID, "booking_history_id": historyID, "recipient_user_id": owner, "type": "BOOKING_CREATED", "recipient_address": "owner@example.com", "payload": map[string]any{"title": "Meeting"}, "scheduled_at": start.Add(-time.Hour), "deduplication_key": "test-event-email"}
	notificationID := id(request("POST", "/notifications", adminToken, notificationBody, 201))
	request("POST", "/notifications", token, notificationBody, 403)
	request("GET", "/notifications/"+notificationID, token, nil, 200)
	request("GET", "/notifications/"+notificationID, otherToken, nil, 404)
	request("PATCH", "/notifications/"+notificationID, adminToken, map[string]any{"status": "SENT", "sent_at": time.Now()}, 200)
	request("GET", "/notifications", token, nil, 200)
	badNotification := map[string]any{}
	for k, v := range notificationBody {
		badNotification[k] = v
	}
	badNotification["booking_id"] = adjacentID
	badNotification["deduplication_key"] = "mismatched-event"
	request("POST", "/notifications", adminToken, badNotification, 400)
	// Admin CRUD is available on all six resources.
	accountID := id(request("POST", "/users", adminToken, map[string]any{"full_name": "Managed User", "email": "managed@example.com", "password": "ManagedPass123!"}, 201))
	request("GET", "/users/"+accountID, adminToken, nil, 200)
	request("PATCH", "/users/"+accountID, adminToken, map[string]any{"full_name": "Renamed User"}, 200)
	for _, path := range []string{"/users", "/rooms", "/booking-series", "/bookings", "/booking-histories", "/notifications"} {
		request("GET", path, adminToken, nil, 200)
	}
	request("DELETE", "/notifications/"+notificationID, adminToken, nil, 204)
	request("GET", "/notifications/"+notificationID, adminToken, nil, 404)
	request("DELETE", "/booking-histories/"+historyID, adminToken, nil, 204)
	request("DELETE", "/users/"+accountID, adminToken, nil, 204)
	request("DELETE", "/booking-series/"+seriesID, token, nil, 409)
	request("DELETE", "/bookings/"+bookingID, token, nil, 204)
	request("GET", "/bookings/"+bookingID, token, nil, 404)
	// Deleting a booking cancels it, so soft deletion cannot leave a ghost reservation.
	request("POST", "/bookings", token, bookingBody(start), 201)
	request("DELETE", "/rooms/"+roomID, adminToken, nil, 204)
	request("GET", "/rooms/"+roomID, token, nil, 404)
	// Authentication must reflect account state from the database, not stale JWT claims.
	request("PATCH", "/users/"+other, adminToken, map[string]any{"is_active": false}, 200)
	request("GET", "/auth/me", otherToken, nil, 401)
	if _, err := client.User.UpdateOneID(admin.ID).SetRole(user.RoleUSER).Save(ctx); err != nil {
		t.Fatal(err)
	}
	request("GET", "/users", adminToken, nil, 403)
}
