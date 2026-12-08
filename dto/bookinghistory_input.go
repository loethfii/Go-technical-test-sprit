package dto

import (
	"fmt"
	"github.com/google/uuid"
	"user-management-go/ent/bookinghistory"
)

type BookingHistoryInput struct {
	BookingID   Field[uuid.UUID]                `json:"booking_id"`
	ActorUserID Field[uuid.UUID]                `json:"actor_user_id"`
	EventType   Field[bookinghistory.EventType] `json:"event_type"`
	BeforeData  Field[map[string]any]           `json:"before_data"`
	AfterData   Field[map[string]any]           `json:"after_data"`
	Reason      Field[string]                   `json:"reason"`
	IsActive    Field[bool]                     `json:"is_active"`
}

func (in *BookingHistoryInput) ActiveProvided() bool { return in.IsActive.Set }
func (in *BookingHistoryInput) Validate(create bool) error {
	if err := Required(in.BookingID, create, false, "booking_id"); err != nil {
		return err
	}
	if err := Identifier(in.BookingID, "booking_id"); err != nil {
		return err
	}
	if err := Identifier(in.ActorUserID, "actor_user_id"); err != nil {
		return err
	}
	if err := Required(in.EventType, create, false, "event_type"); err != nil {
		return err
	}
	if in.EventType.Set {
		if err := bookinghistory.EventTypeValidator(in.EventType.Value); err != nil {
			return fmt.Errorf("invalid event_type")
		}
	}
	if err := Required(in.AfterData, create, false, "after_data"); err != nil {
		return err
	}
	if err := Required(in.IsActive, create, true, "is_active"); err != nil {
		return err
	}
	return nil
}
