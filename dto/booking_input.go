package dto

import (
	"fmt"
	"github.com/google/uuid"
	"time"
	"user-management-go/ent/booking"
)

type BookingInput struct {
	RoomID             Field[uuid.UUID]      `json:"room_id"`
	UserID             Field[uuid.UUID]      `json:"user_id"`
	SeriesID           Field[uuid.UUID]      `json:"series_id"`
	OriginalStartsAt   Field[time.Time]      `json:"original_starts_at"`
	Title              Field[string]         `json:"title"`
	Description        Field[string]         `json:"description"`
	StartsAt           Field[time.Time]      `json:"starts_at"`
	EndsAt             Field[time.Time]      `json:"ends_at"`
	Status             Field[booking.Status] `json:"status"`
	CheckInDeadlineAt  Field[time.Time]      `json:"check_in_deadline_at"`
	CheckedInAt        Field[time.Time]      `json:"checked_in_at"`
	CancelledAt        Field[time.Time]      `json:"cancelled_at"`
	CancellationReason Field[string]         `json:"cancellation_reason"`
	ReleasedAt         Field[time.Time]      `json:"released_at"`
	IsActive           Field[bool]           `json:"is_active"`
}

func (in *BookingInput) ActiveProvided() bool { return in.IsActive.Set }
func (in *BookingInput) Validate(create bool) error {
	if err := Required(in.RoomID, create, false, "room_id"); err != nil {
		return err
	}
	if err := Identifier(in.RoomID, "room_id"); err != nil {
		return err
	}
	if err := Required(in.UserID, create, false, "user_id"); err != nil {
		return err
	}
	if err := Identifier(in.UserID, "user_id"); err != nil {
		return err
	}
	if err := Identifier(in.SeriesID, "series_id"); err != nil {
		return err
	}
	if in.OriginalStartsAt.Set && !in.OriginalStartsAt.Null && in.OriginalStartsAt.Value.IsZero() {
		return fmt.Errorf("original_starts_at must be a valid non-zero timestamp")
	}
	if err := Required(in.Title, create, false, "title"); err != nil {
		return err
	}
	if err := Text(in.Title, 200, "title"); err != nil {
		return err
	}
	if err := Required(in.StartsAt, create, false, "starts_at"); err != nil {
		return err
	}
	if in.StartsAt.Set && !in.StartsAt.Null && in.StartsAt.Value.IsZero() {
		return fmt.Errorf("starts_at must be a valid non-zero timestamp")
	}
	if err := Required(in.EndsAt, create, false, "ends_at"); err != nil {
		return err
	}
	if in.EndsAt.Set && !in.EndsAt.Null && in.EndsAt.Value.IsZero() {
		return fmt.Errorf("ends_at must be a valid non-zero timestamp")
	}
	if err := Required(in.Status, create, true, "status"); err != nil {
		return err
	}
	if in.Status.Set {
		if err := booking.StatusValidator(in.Status.Value); err != nil {
			return fmt.Errorf("invalid status")
		}
	}
	if err := Required(in.CheckInDeadlineAt, create, false, "check_in_deadline_at"); err != nil {
		return err
	}
	if in.CheckInDeadlineAt.Set && !in.CheckInDeadlineAt.Null && in.CheckInDeadlineAt.Value.IsZero() {
		return fmt.Errorf("check_in_deadline_at must be a valid non-zero timestamp")
	}
	if in.CheckedInAt.Set && !in.CheckedInAt.Null && in.CheckedInAt.Value.IsZero() {
		return fmt.Errorf("checked_in_at must be a valid non-zero timestamp")
	}
	if in.CancelledAt.Set && !in.CancelledAt.Null && in.CancelledAt.Value.IsZero() {
		return fmt.Errorf("cancelled_at must be a valid non-zero timestamp")
	}
	if in.ReleasedAt.Set && !in.ReleasedAt.Null && in.ReleasedAt.Value.IsZero() {
		return fmt.Errorf("released_at must be a valid non-zero timestamp")
	}
	if err := Required(in.IsActive, create, true, "is_active"); err != nil {
		return err
	}
	return nil
}
