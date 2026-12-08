package dto

import (
	"fmt"
	"github.com/google/uuid"
	"time"
)

type BookingSeriesInput struct {
	RoomID          Field[uuid.UUID] `json:"room_id"`
	UserID          Field[uuid.UUID] `json:"user_id"`
	Title           Field[string]    `json:"title"`
	Description     Field[string]    `json:"description"`
	Timezone        Field[string]    `json:"timezone"`
	StartsAt        Field[time.Time] `json:"starts_at"`
	DurationMinutes Field[int]       `json:"duration_minutes"`
	RecurrenceRule  Field[string]    `json:"recurrence_rule"`
	IsActive        Field[bool]      `json:"is_active"`
}

func (in *BookingSeriesInput) ActiveProvided() bool { return in.IsActive.Set }
func (in *BookingSeriesInput) Validate(create bool) error {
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
	if err := Required(in.Title, create, false, "title"); err != nil {
		return err
	}
	if err := Text(in.Title, 200, "title"); err != nil {
		return err
	}
	if err := Required(in.Timezone, create, true, "timezone"); err != nil {
		return err
	}
	if err := Text(in.Timezone, 100, "timezone"); err != nil {
		return err
	}
	if err := Required(in.StartsAt, create, false, "starts_at"); err != nil {
		return err
	}
	if in.StartsAt.Set && !in.StartsAt.Null && in.StartsAt.Value.IsZero() {
		return fmt.Errorf("starts_at must be a valid non-zero timestamp")
	}
	if err := Required(in.DurationMinutes, create, false, "duration_minutes"); err != nil {
		return err
	}
	if in.DurationMinutes.Set && in.DurationMinutes.Value <= 0 {
		return fmt.Errorf("duration_minutes must be positive")
	}
	if err := Required(in.RecurrenceRule, create, false, "recurrence_rule"); err != nil {
		return err
	}
	if err := Text(in.RecurrenceRule, 0, "recurrence_rule"); err != nil {
		return err
	}
	if err := Required(in.IsActive, create, true, "is_active"); err != nil {
		return err
	}
	return nil
}
