package routes_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"user-management-go/ent"
	"user-management-go/handlers"
	"user-management-go/routes"
	"user-management-go/services"
)

func testApp() *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler})
	routes.SetupRoutes(app, ent.NewClient(), services.AuthConfig{Secret: []byte("test-secret-at-least-thirty-two-bytes"), TTL: time.Hour, Issuer: "test"})
	return app
}
func TestAuthRateLimit(t *testing.T) {
	app := testApp()
	for i := 0; i < 11; i++ {
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"email":"test@example.com"}`))
		req.Header.Set("Content-Type", "application/json")
		response, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		expected := 400
		if i == 10 {
			expected = 429
		}
		if response.StatusCode != expected {
			t.Fatalf("attempt %d: expected %d got %d", i+1, expected, response.StatusCode)
		}
		var body struct {
			Success bool `json:"success"`
		}
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if body.Success {
			t.Fatal("error response reported success")
		}
	}
}
func TestEveryResourceRequiresBearerToken(t *testing.T) {
	app := testApp()
	for _, resource := range []string{"users", "rooms", "booking-series", "bookings", "booking-histories", "notifications"} {
		for _, method := range []string{"GET", "POST", "PATCH", "DELETE"} {
			path := "/api/v1/" + resource
			if method == "PATCH" || method == "DELETE" {
				path += "/00000000-0000-0000-0000-000000000001"
			}
			response, err := app.Test(httptest.NewRequest(method, path, nil))
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if response.StatusCode != 401 {
				t.Errorf("%s %s: got %d", method, path, response.StatusCode)
			}
		}
	}
}
