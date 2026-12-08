// Package seeds provides insert-only demo fixtures for an explicitly enabled local environment.
package seeds

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"user-management-go/ent"
	"user-management-go/ent/bookinghistory"
	"user-management-go/ent/notification"
	"user-management-go/ent/user"
)

// Public credentials and fixed UUIDs belong only to the local demo dataset.
const (
	AdminEmail    = "admin@example.com"
	AdminPassword = "Admin123!"
	UserEmail     = "user@example.com"
	UserPassword  = "User123!"
)

var (
	AdminID        = uuid.MustParse("10000000-0000-4000-8000-000000000001")
	UserID         = uuid.MustParse("10000000-0000-4000-8000-000000000002")
	RoomID         = uuid.MustParse("20000000-0000-4000-8000-000000000001")
	SeriesID       = uuid.MustParse("30000000-0000-4000-8000-000000000001")
	BookingID      = uuid.MustParse("40000000-0000-4000-8000-000000000001")
	HistoryID      = uuid.MustParse("50000000-0000-4000-8000-000000000001")
	NotificationID = uuid.MustParse("60000000-0000-4000-8000-000000000001")
)

// Local creates a linked fixture atomically. Conflicts on a fixture ID do nothing:
// existing passwords, roles, soft deletes and user edits are preserved on every rerun.
// Ent reports sql.ErrNoRows when PostgreSQL skips INSERT ... DO NOTHING;
// that successful no-op is accepted, while real constraint errors still roll back.
// A different record occupying a fixture email/code fails and rolls back instead of being promoted.
func Local(ctx context.Context, client *ent.Client, now time.Time) (err error) {
	tx, err := client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin local seed transaction: %w", err)
	}
	defer tx.Rollback()
	adminHash, err := bcrypt.GenerateFromPassword([]byte(AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	userHash, err := bcrypt.GenerateFromPassword([]byte(UserPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	db := tx.Client()
	for _, account := range []struct {
		id                uuid.UUID
		name, email, hash string
		role              user.Role
	}{
		{AdminID, "Demo Administrator", AdminEmail, string(adminHash), user.RoleADMIN},
		{UserID, "Demo User", UserEmail, string(userHash), user.RoleUSER},
	} {
		err = db.User.Create().SetID(account.id).SetFullName(account.name).SetEmail(account.email).
			SetPasswordHash(account.hash).SetRole(account.role).
			OnConflict(entsql.ConflictColumns("id")).DoNothing().Exec(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("seed local account: %w", err)
		}
	}
	err = db.Room.Create().SetID(RoomID).SetCode("DEMO-ROOM-001").SetName("Demo Meeting Room").
		SetLocation("Floor 1").SetCapacity(8).SetDescription("Local development demo room").
		OnConflict(entsql.ConflictColumns("id")).DoNothing().Exec(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("seed room: %w", err)
	}
	// Tomorrow at 09:00 Jakarta; reruns never move an already-created fixture.
	zone := time.FixedZone("Asia/Jakarta", 7*60*60)
	day := now.In(zone).AddDate(0, 0, 1)
	start := time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, zone)
	end := start.Add(time.Hour)
	err = db.BookingSeries.Create().SetID(SeriesID).SetRoomID(RoomID).SetUserID(UserID).
		SetTitle("Demo Planning Series").SetTimezone("Asia/Jakarta").SetStartsAt(start).
		SetDurationMinutes(60).SetRecurrenceRule("FREQ=DAILY;COUNT=1").
		OnConflict(entsql.ConflictColumns("id")).DoNothing().Exec(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("seed series: %w", err)
	}
	err = db.Booking.Create().SetID(BookingID).SetRoomID(RoomID).SetUserID(UserID).
		SetSeriesID(SeriesID).SetOriginalStartsAt(start).SetTitle("Demo Planning Meeting").
		SetStartsAt(start).SetEndsAt(end).SetCheckInDeadlineAt(start.Add(10 * time.Minute)).
		OnConflict(entsql.ConflictColumns("id")).DoNothing().Exec(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("seed booking: %w", err)
	}
	// Use the stored row on reruns so a newly restored fixture references the actual snapshot.
	saved, err := db.Booking.Get(ctx, BookingID)
	if err != nil {
		return fmt.Errorf("read seeded booking: %w", err)
	}
	snapshot := map[string]any{"id": saved.ID, "title": saved.Title, "starts_at": saved.StartsAt, "ends_at": saved.EndsAt, "status": saved.Status}
	err = db.BookingHistory.Create().SetID(HistoryID).SetBookingID(BookingID).SetActorUserID(UserID).
		SetEventType(bookinghistory.EventTypeCREATED).SetAfterData(snapshot).SetReason("Local demo fixture").
		OnConflict(entsql.ConflictColumns("id")).DoNothing().Exec(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("seed history: %w", err)
	}
	err = db.Notification.Create().SetID(NotificationID).SetBookingID(BookingID).SetBookingHistoryID(HistoryID).
		SetRecipientUserID(UserID).SetRecipientAddress(UserEmail).SetType(notification.TypeBOOKING_CREATED).
		SetPayload(snapshot).SetScheduledAt(saved.StartsAt.Add(-time.Hour)).SetDeduplicationKey("local-demo-booking-created-v1").
		OnConflict(entsql.ConflictColumns("id")).DoNothing().Exec(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("seed notification: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit local seed transaction: %w", err)
	}
	return nil
}
