package dto

import (
	"github.com/google/uuid"
	"time"
	"user-management-go/ent/booking"
)

// BookingFilter uses a half-open overlap window, not a start-date-only filter.
type BookingFilter struct {
	StartsAt *time.Time
	EndsAt   *time.Time
	RoomID   *uuid.UUID
	Status   *booking.Status
}

type AvailabilityFilter struct {
	StartsAt time.Time
	EndsAt   time.Time
	Capacity int
}

type CancelBookingInput struct {
	Reason string `json:"reason"`
}
