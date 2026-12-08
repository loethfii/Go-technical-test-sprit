package dto

import (
	"fmt"
	"github.com/google/uuid"
	"time"
	"user-management-go/ent/notification"
)

type NotificationInput struct {
	BookingID        Field[uuid.UUID]           `json:"booking_id"`
	BookingHistoryID Field[uuid.UUID]           `json:"booking_history_id"`
	RecipientUserID  Field[uuid.UUID]           `json:"recipient_user_id"`
	Type             Field[notification.Type]   `json:"type"`
	Channel          Field[string]              `json:"channel"`
	RecipientAddress Field[string]              `json:"recipient_address"`
	Payload          Field[map[string]any]      `json:"payload"`
	Status           Field[notification.Status] `json:"status"`
	ScheduledAt      Field[time.Time]           `json:"scheduled_at"`
	SentAt           Field[time.Time]           `json:"sent_at"`
	Attempts         Field[int]                 `json:"attempts"`
	LockedUntil      Field[time.Time]           `json:"locked_until"`
	LastError        Field[string]              `json:"last_error"`
	DeduplicationKey Field[string]              `json:"deduplication_key"`
	IsActive         Field[bool]                `json:"is_active"`
}

func (in *NotificationInput) ActiveProvided() bool { return in.IsActive.Set }
func (in *NotificationInput) Validate(create bool) error {
	if err := Required(in.BookingID, create, false, "booking_id"); err != nil {
		return err
	}
	if err := Identifier(in.BookingID, "booking_id"); err != nil {
		return err
	}
	if err := Required(in.BookingHistoryID, create, false, "booking_history_id"); err != nil {
		return err
	}
	if err := Identifier(in.BookingHistoryID, "booking_history_id"); err != nil {
		return err
	}
	if err := Required(in.RecipientUserID, create, false, "recipient_user_id"); err != nil {
		return err
	}
	if err := Identifier(in.RecipientUserID, "recipient_user_id"); err != nil {
		return err
	}
	if err := Required(in.Type, create, false, "type"); err != nil {
		return err
	}
	if in.Type.Set {
		if err := notification.TypeValidator(in.Type.Value); err != nil {
			return fmt.Errorf("invalid type")
		}
	}
	if err := Required(in.Channel, create, true, "channel"); err != nil {
		return err
	}
	if err := Text(in.Channel, 20, "channel"); err != nil {
		return err
	}
	if err := Required(in.RecipientAddress, create, false, "recipient_address"); err != nil {
		return err
	}
	if err := Text(in.RecipientAddress, 254, "recipient_address"); err != nil {
		return err
	}
	if err := Required(in.Payload, create, false, "payload"); err != nil {
		return err
	}
	if err := Required(in.Status, create, true, "status"); err != nil {
		return err
	}
	if in.Status.Set {
		if err := notification.StatusValidator(in.Status.Value); err != nil {
			return fmt.Errorf("invalid status")
		}
	}
	if err := Required(in.ScheduledAt, create, false, "scheduled_at"); err != nil {
		return err
	}
	if in.ScheduledAt.Set && !in.ScheduledAt.Null && in.ScheduledAt.Value.IsZero() {
		return fmt.Errorf("scheduled_at must be a valid non-zero timestamp")
	}
	if in.SentAt.Set && !in.SentAt.Null && in.SentAt.Value.IsZero() {
		return fmt.Errorf("sent_at must be a valid non-zero timestamp")
	}
	if err := Required(in.Attempts, create, true, "attempts"); err != nil {
		return err
	}
	if in.Attempts.Set && in.Attempts.Value < 0 {
		return fmt.Errorf("attempts cannot be negative")
	}
	if in.LockedUntil.Set && !in.LockedUntil.Null && in.LockedUntil.Value.IsZero() {
		return fmt.Errorf("locked_until must be a valid non-zero timestamp")
	}
	if err := Required(in.DeduplicationKey, create, false, "deduplication_key"); err != nil {
		return err
	}
	if err := Text(in.DeduplicationKey, 255, "deduplication_key"); err != nil {
		return err
	}
	if err := Required(in.IsActive, create, true, "is_active"); err != nil {
		return err
	}
	return nil
}
