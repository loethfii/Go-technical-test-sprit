package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/booking"
	"user-management-go/ent/bookinghistory"
	"user-management-go/ent/notification"
	"user-management-go/handlers"
	"user-management-go/repositories"
	"user-management-go/routes"
	"user-management-go/services"
)

type bookingFixture struct {
	client            *ent.Client
	workflow          *services.BookingWorkflow
	series            *services.SeriesWorkflow
	owner, other      dto.Principal
	room              *ent.Room
	app               *fiber.App
	token, otherToken string
}

func newBookingFixture(t *testing.T) *bookingFixture {
	t.Helper()
	client := integrationClient(t)
	ctx := context.Background()
	repo := &repositories.BookingWorkflowRepository{Client: client}
	config := services.AuthConfig{Secret: []byte("workflow-secret-test-at-least-32-bytes"), TTL: time.Hour, Issuer: "test"}
	auth := &services.AuthService{Repo: repositories.NewReferences(client), Config: config}
	a, err := auth.Register(ctx, "Owner", "owner@example.com", "TestPass123!")
	if err != nil {
		t.Fatal(err)
	}
	b, err := auth.Register(ctx, "Other", "other@example.com", "TestPass123!")
	if err != nil {
		t.Fatal(err)
	}
	room, err := client.Room.Create().SetCode("ROOM-A").SetName("A").SetLocation("Floor 1").SetCapacity(8).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler})
	routes.SetupRoutes(app, client, config)
	return &bookingFixture{client, services.NewBookingWorkflow(repo), services.NewSeriesWorkflow(repo), dto.Principal{ID: a.User.ID, Role: "USER"}, dto.Principal{ID: b.User.ID, Role: "USER"}, room, app, a.AccessToken, b.AccessToken}
}
func (f *bookingFixture) input(at time.Time) *dto.BookingInput {
	return &dto.BookingInput{RoomID: dto.Present(f.room.ID), UserID: dto.Present(f.owner.ID), Title: dto.Present("Planning"), StartsAt: dto.Present(at), EndsAt: dto.Present(at.Add(time.Hour)), CheckInDeadlineAt: dto.Present(at.Add(10 * time.Minute))}
}
func (f *bookingFixture) seriesInput(at time.Time, count string) *dto.BookingSeriesInput {
	return &dto.BookingSeriesInput{RoomID: dto.Present(f.room.ID), UserID: dto.Present(f.owner.ID), Title: dto.Present("Daily planning"), StartsAt: dto.Present(at), DurationMinutes: dto.Present(60), Timezone: dto.Present("Asia/Jakarta"), RecurrenceRule: dto.Present("FREQ=DAILY;COUNT=" + count)}
}
func (f *bookingFixture) request(t *testing.T, method, path, token string, body any, expected int) apiResponse {
	t.Helper()
	var raw []byte
	var err error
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
	res, err := f.app.Test(req, 10000)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode != expected {
		t.Fatalf("%s %s: got %d expected %d: %s", method, path, res.StatusCode, expected, data)
	}
	var out apiResponse
	if expected != 204 {
		if err = json.Unmarshal(data, &out); err != nil {
			t.Fatal(err)
		}
	}
	return out
}
func TestBookingActionsAndQueries(t *testing.T) {
	f := newBookingFixture(t)
	ctx := context.Background()
	future := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	b, err := f.workflow.Create(ctx, f.input(future), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := f.client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(b.ID)).Count(ctx); n != 1 {
		t.Fatal("missing atomic creation history")
	}
	if n, _ := f.client.Notification.Query().Where(notification.BookingIDEQ(b.ID), notification.StatusEQ(notification.StatusPENDING)).Count(ctx); n != 2 {
		t.Fatal("expected creation event and reminder")
	}
	window := "?starts_at=" + url.QueryEscape(future.Format(time.RFC3339)) + "&ends_at=" + url.QueryEscape(future.Add(time.Hour).Format(time.RFC3339))
	if out := f.request(t, "GET", "/rooms/availability"+window, f.otherToken, nil, 200); out.Meta.Total != 0 {
		t.Fatal("availability ignored other owner's reservation")
	}
	adjacent := "?starts_at=" + url.QueryEscape(future.Add(time.Hour).Format(time.RFC3339)) + "&ends_at=" + url.QueryEscape(future.Add(2*time.Hour).Format(time.RFC3339))
	if out := f.request(t, "GET", "/rooms/availability"+adjacent, f.token, nil, 200); out.Meta.Total != 1 {
		t.Fatal("half-open adjacent window should be available")
	}
	if out := f.request(t, "GET", "/rooms/availability"+adjacent+"&capacity=9", f.token, nil, 200); out.Meta.Total != 0 {
		t.Fatal("capacity ignored")
	}
	f.request(t, "GET", "/rooms/availability", f.token, nil, 400)
	f.request(t, "GET", "/rooms/availability"+window+"&capacity=no", f.token, nil, 400)
	f.request(t, "GET", "/rooms/availability"+window, "", nil, 401)
	filter := window + "&room_id=" + f.room.ID.String() + "&status=CONFIRMED"
	if out := f.request(t, "GET", "/bookings"+filter, f.token, nil, 200); out.Meta.Total != 1 {
		t.Fatal("calendar filter failed")
	}
	if out := f.request(t, "GET", "/bookings"+filter, f.otherToken, nil, 200); out.Meta.Total != 0 {
		t.Fatal("calendar leaked ownership")
	}
	f.request(t, "GET", "/bookings?status=unknown", f.token, nil, 400)
	f.request(t, "GET", "/bookings?starts_at=bad", f.token, nil, 400)
	f.request(t, "GET", "/bookings?room_id=bad", f.token, nil, 400)
	f.request(t, "POST", "/bookings/"+b.ID.String()+"/check-in", f.token, nil, 409)
	f.request(t, "POST", "/bookings/"+b.ID.String()+"/cancel", f.otherToken, map[string]any{"reason": "not mine"}, 404)
	f.request(t, "GET", "/bookings/"+b.ID.String()+"/history", f.otherToken, nil, 404)
	f.request(t, "PATCH", "/bookings/"+b.ID.String(), f.token, map[string]any{"status": "RELEASED"}, 400)
	f.request(t, "PATCH", "/bookings/"+b.ID.String(), f.token, map[string]any{"checked_in_at": time.Now()}, 400)
	// A conflicting reschedule must not leave history/jobs from a rejected edit.
	blocker, err := f.workflow.Create(ctx, f.input(future.Add(2*time.Hour)), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	f.request(t, "PATCH", "/bookings/"+b.ID.String(), f.token, map[string]any{"starts_at": blocker.StartsAt, "ends_at": blocker.EndsAt, "check_in_deadline_at": blocker.CheckInDeadlineAt}, 409)
	if n, _ := f.client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(b.ID)).Count(ctx); n != 1 {
		t.Fatal("failed reschedule leaked history")
	}
	if n, _ := f.client.Notification.Query().Where(notification.BookingIDEQ(b.ID), notification.StatusEQ(notification.StatusPENDING)).Count(ctx); n != 2 {
		t.Fatal("failed reschedule invalidated valid notifications")
	}
	// Successful edits cancel old reminders and record a before/after snapshot.
	f.request(t, "PATCH", "/bookings/"+b.ID.String(), f.token, map[string]any{"title": "Updated"}, 200)
	histories, err := f.client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(b.ID)).All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(histories) != 2 {
		t.Fatal("edit history missing")
	}
	pending, _ := f.client.Notification.Query().Where(notification.BookingIDEQ(b.ID), notification.StatusEQ(notification.StatusPENDING)).Count(ctx)
	if pending != 2 {
		t.Fatal("stale jobs not cancelled")
	}
	f.request(t, "POST", "/bookings/"+b.ID.String()+"/cancel", f.token, map[string]any{"reason": "Changed plans"}, 200)
	f.request(t, "POST", "/bookings/"+b.ID.String()+"/cancel", f.token, map[string]any{"reason": "Repeated"}, 200)
	if n, _ := f.client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(b.ID)).Count(ctx); n != 3 {
		t.Fatal("cancel retry duplicated history")
	}
	if out := f.request(t, "GET", "/bookings/"+b.ID.String()+"/history", f.token, nil, 200); out.Meta.Total != 3 {
		t.Fatal("nested history missing")
	}
	if out := f.request(t, "GET", "/rooms/availability"+window, f.token, nil, 200); out.Meta.Total != 1 {
		t.Fatal("cancel did not release slot")
	}
	// Check-in windows and idempotency use server time, not request timestamps.
	current, err := f.workflow.Create(ctx, f.input(time.Now().Add(-time.Minute)), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		f.request(t, "POST", "/bookings/"+current.ID.String()+"/check-in", f.token, nil, 200)
	}
	if n, _ := f.client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(current.ID), bookinghistory.EventTypeEQ(bookinghistory.EventTypeCHECKED_IN)).Count(ctx); n != 1 {
		t.Fatal("check-in retry duplicated history")
	}
	expired, err := f.workflow.Create(ctx, f.input(time.Now().Add(-2*time.Hour)), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	f.request(t, "POST", "/bookings/"+expired.ID.String()+"/check-in", f.token, nil, 409)
}
func TestRecurringAtomicityAndCancel(t *testing.T) {
	f := newBookingFixture(t)
	ctx := context.Background()
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	existing, err := f.workflow.Create(ctx, f.input(start.Add(24*time.Hour)), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.series.Create(ctx, f.seriesInput(start, "3"), f.owner); err == nil {
		t.Fatal("conflicting occurrence accepted")
	}
	if n, _ := f.client.BookingSeries.Query().Count(ctx); n != 0 {
		t.Fatal("series was not rolled back")
	}
	if n, _ := f.client.Booking.Query().Count(ctx); n != 1 {
		t.Fatal("partial occurrences survived rollback")
	}
	if n, _ := f.client.BookingHistory.Query().Count(ctx); n != 1 {
		t.Fatal("partial histories survived rollback")
	}
	if n, _ := f.client.Notification.Query().Count(ctx); n != 2 {
		t.Fatal("partial notifications survived rollback")
	}
	if _, err = f.workflow.Cancel(ctx, existing.ID, f.owner, "Replaced by series"); err != nil {
		t.Fatal(err)
	}
	series, err := f.series.Create(ctx, f.seriesInput(start, "3"), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	occurrences, err := f.client.Booking.Query().Where(booking.SeriesIDEQ(series.ID)).Order(ent.Asc(booking.FieldStartsAt)).All(ctx)
	if err != nil || len(occurrences) != 3 {
		t.Fatal("missing recurring occurrences", err)
	}
	original := *occurrences[0].OriginalStartsAt
	updated, err := f.workflow.Update(ctx, occurrences[0].ID, &dto.BookingInput{StartsAt: dto.Present(start.Add(2 * time.Hour)), EndsAt: dto.Present(start.Add(3 * time.Hour)), CheckInDeadlineAt: dto.Present(start.Add(2*time.Hour + 10*time.Minute))}, f.owner)
	if err != nil || !updated.OriginalStartsAt.Equal(original) {
		t.Fatal("occurrence origin changed", err)
	}
	f.request(t, "POST", "/booking-series/"+series.ID.String()+"/cancel", f.otherToken, map[string]any{"reason": "not mine"}, 404)
	f.request(t, "POST", "/booking-series/"+series.ID.String()+"/cancel", f.token, map[string]any{"reason": "Cancelled series"}, 200)
	if n, _ := f.client.Booking.Query().Where(booking.SeriesIDEQ(series.ID), booking.StatusEQ(booking.StatusCANCELLED)).Count(ctx); n != 3 {
		t.Fatal("series cancellation incomplete")
	}
	if n, _ := f.series.Cancel(ctx, series.ID, f.owner, "Again"); n != 0 {
		t.Fatal("series cancellation not idempotent")
	}
	if _, err = f.workflow.Update(ctx, occurrences[0].ID, &dto.BookingInput{Title: dto.Present("revived")}, f.owner); err == nil {
		t.Fatal("terminal booking edit accepted")
	}
	attach := f.input(start.Add(48 * time.Hour))
	attach.SeriesID = dto.Present(series.ID)
	attach.OriginalStartsAt = dto.Present(attach.StartsAt.Value)
	if _, err = f.workflow.Create(ctx, attach, f.owner); err == nil {
		t.Fatal("attached booking to inactive series")
	}
}
func TestSeriesCancelPreservesStartedOccurrence(t *testing.T) {
	f := newBookingFixture(t)
	ctx := context.Background()
	start := time.Now().UTC().Add(-5 * time.Minute).Truncate(time.Second)
	series, err := f.series.Create(ctx, f.seriesInput(start, "2"), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	n, err := f.series.Cancel(ctx, series.ID, f.owner, "Cancel future meetings")
	if err != nil || n != 1 {
		t.Fatal("expected only future occurrence cancelled", n, err)
	}
	current, err := f.client.Booking.Query().Where(booking.SeriesIDEQ(series.ID), booking.StartsAtEQ(start)).Only(ctx)
	if err != nil || current.Status != booking.StatusCONFIRMED {
		t.Fatal("started occurrence was changed", err)
	}
	if _, err = f.workflow.CheckIn(ctx, current.ID, f.owner); err != nil {
		t.Fatal("inactive series blocked check-in of preserved occurrence", err)
	}
}

func TestConcurrentBookingActions(t *testing.T) {
	f := newBookingFixture(t)
	ctx := context.Background()
	b, err := f.workflow.Create(ctx, f.input(time.Now().Add(-time.Minute)), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-start; _, e := f.workflow.CheckIn(ctx, b.ID, f.owner); results <- e }()
	go func() { <-start; _, e := f.workflow.Cancel(ctx, b.ID, f.owner, "Concurrent cancel"); results <- e }()
	close(start)
	for i := 0; i < 2; i++ {
		if e := <-results; e != nil {
			var api *dto.APIError
			if !errors.As(e, &api) || api.Status != 409 {
				t.Fatal(e)
			}
		}
	}
	final, err := f.client.Booking.Get(ctx, b.ID)
	if err != nil || final.Status != booking.StatusCANCELLED {
		t.Fatal("cancel/check-in race left invalid status", err)
	}
	if n, _ := f.client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(b.ID), bookinghistory.EventTypeEQ(bookinghistory.EventTypeCANCELLED)).Count(ctx); n != 1 {
		t.Fatal("duplicate/missing cancellation")
	}
	// Simultaneous partial edits must preserve both fields and serialize snapshots.
	future, err := f.workflow.Create(ctx, f.input(time.Now().Add(48*time.Hour)), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	errs := make(chan error, 2)
	for _, in := range []*dto.BookingInput{{Title: dto.Present("New title")}, {Description: dto.Present("New description")}} {
		go func(in *dto.BookingInput) {
			defer wg.Done()
			_, e := f.workflow.Update(ctx, future.ID, in, f.owner)
			errs <- e
		}(in)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	histories, err := f.client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(future.ID)).Order(ent.Asc(bookinghistory.FieldCreatedAt)).All(ctx)
	if err != nil || len(histories) != 3 || !reflect.DeepEqual(histories[0].AfterData, histories[1].BeforeData) || !reflect.DeepEqual(histories[1].AfterData, histories[2].BeforeData) {
		t.Fatal("concurrent audit snapshots do not form a serial history", err)
	}
	final, err = f.client.Booking.Get(ctx, future.ID)
	if err != nil || final.Title != "New title" || final.Description == nil || *final.Description != "New description" {
		t.Fatal("partial edit lost an update", err)
	}
}

func TestBookingTransactionRollsBackOnNotificationFailure(t *testing.T) {
	f := newBookingFixture(t)
	ctx := context.Background()
	f.client.Notification.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			return nil, errors.New("injected notification failure")
		})
	})
	if _, err := f.workflow.Create(ctx, f.input(time.Now().Add(24*time.Hour)), f.owner); err == nil {
		t.Fatal("injected failure ignored")
	}
	if n, _ := f.client.Booking.Query().Count(ctx); n != 0 {
		t.Fatal("booking survived failed notification")
	}
	if n, _ := f.client.BookingHistory.Query().Count(ctx); n != 0 {
		t.Fatal("history survived failed notification")
	}
}
func TestConcurrentSeriesCancelAndOccurrenceEdit(t *testing.T) {
	f := newBookingFixture(t)
	ctx := context.Background()
	start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	series, err := f.series.Create(ctx, f.seriesInput(start, "3"), f.owner)
	if err != nil {
		t.Fatal(err)
	}
	item, err := f.client.Booking.Query().Where(booking.SeriesIDEQ(series.ID)).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gate := make(chan struct{})
	results := make(chan error, 2)
	go func() { <-gate; _, e := f.series.Cancel(ctx, series.ID, f.owner, "Cancel series"); results <- e }()
	go func() {
		<-gate
		_, e := f.workflow.Update(ctx, item.ID, &dto.BookingInput{Title: dto.Present("Concurrent edit")}, f.owner)
		results <- e
	}()
	close(gate)
	for i := 0; i < 2; i++ {
		if e := <-results; e != nil {
			var api *dto.APIError
			if !errors.As(e, &api) || api.Status != 409 {
				t.Fatal(e)
			}
		}
	}
	if n, _ := f.client.Booking.Query().Where(booking.SeriesIDEQ(series.ID), booking.StatusEQ(booking.StatusCANCELLED)).Count(ctx); n != 3 {
		t.Fatal("series cancel raced with occurrence edit")
	}
	if n, _ := f.client.Notification.Query().Where(notification.TypeEQ(notification.TypeBOOKING_REMINDER), notification.StatusEQ(notification.StatusPENDING)).Count(ctx); n != 0 {
		t.Fatal("stale reminders survived series cancel")
	}
}
