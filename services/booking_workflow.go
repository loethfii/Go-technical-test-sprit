package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/booking"
	"user-management-go/ent/bookinghistory"
	"user-management-go/repositories"
)

type BookingWorkflow struct {
	*Resource[*ent.Booking, *dto.BookingInput]
	Store *repositories.BookingWorkflowRepository
}

func NewBookingWorkflow(store *repositories.BookingWorkflowRepository) *BookingWorkflow {
	return &BookingWorkflow{NewBookingService(repositories.NewBookingRepository(store.Client), repositories.NewReferences(store.Client)), store}
}
func managedBookingFields(in *dto.BookingInput) error {
	if in.CheckedInAt.Set || in.CancelledAt.Set || in.ReleasedAt.Set {
		return dto.BadRequest("Lifecycle timestamps are managed by booking actions")
	}
	return nil
}
func (s *BookingWorkflow) Create(ctx context.Context, in *dto.BookingInput, p dto.Principal) (out *ent.Booking, err error) {
	if err = in.Validate(true); err != nil {
		return nil, dto.BadRequest(err.Error())
	}
	if err = managedBookingFields(in); err != nil {
		return nil, err
	}
	if in.CancellationReason.Set {
		return nil, dto.BadRequest("New bookings cannot have a cancellation reason")
	}
	if in.Status.Set && in.Status.Value != booking.StatusCONFIRMED {
		return nil, dto.BadRequest("New bookings must be CONFIRMED")
	}
	err = s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		if in.SeriesID.Set && !in.SeriesID.Null {
			parent, e := tx.LockSeries(ctx, in.SeriesID.Value, repositories.Scope{})
			if e != nil {
				return relationError(e, "series_id")
			}
			if !parent.IsActive {
				return dto.Conflict("Series is cancelled or inactive")
			}
		}
		if e := tx.LockRooms(ctx, in.RoomID.Value); e != nil {
			return e
		}
		var e error
		if e = tx.LockOwner(ctx, in.UserID.Value); e != nil {
			return relationError(e, "user_id")
		}
		out, e = NewBookingService(tx.Bookings(), tx.Refs()).Create(ctx, in, p)
		if e != nil {
			return e
		}
		// Reload database precision/defaults before capturing the creation snapshot.
		out, e = tx.Bookings().Get(ctx, out.ID, s.scope(p))
		if e != nil {
			return e
		}
		return tx.Event(ctx, nil, out, p.ID, bookinghistory.EventTypeCREATED, "", time.Now())
	})
	if err != nil {
		return nil, err
	}
	return out.Unwrap(), nil
}
func (s *BookingWorkflow) Update(ctx context.Context, id uuid.UUID, in *dto.BookingInput, p dto.Principal) (out *ent.Booking, err error) {
	if e := in.Validate(false); e != nil {
		return nil, dto.BadRequest(e.Error())
	}
	if err = managedBookingFields(in); err != nil {
		return nil, err
	}
	if in.SeriesID.Set || in.OriginalStartsAt.Set {
		return nil, dto.BadRequest("Occurrence series_id and original_starts_at are immutable")
	}
	err = s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		var destination *uuid.UUID
		if in.RoomID.Set {
			destination = &in.RoomID.Value
		}
		before, e := tx.LockBooking(ctx, id, s.scope(p), destination)
		if e != nil {
			return e
		}
		if in.Status.Set && in.Status.Value == booking.StatusCANCELLED {
			if in.RoomID.Set || in.UserID.Set || in.Title.Set || in.Description.Set || in.StartsAt.Set || in.EndsAt.Set || in.CheckInDeadlineAt.Set || in.IsActive.Set {
				return dto.BadRequest("Cancel separately from schedule/content changes")
			}
			out, e = cancelLocked(ctx, tx, before, s.scope(p), p, in.CancellationReason.Value, false)
			return e
		}
		if before.Status != booking.StatusCONFIRMED {
			return dto.Conflict("Only CONFIRMED bookings can be edited")
		}
		if in.Status.Set && in.Status.Value != before.Status {
			return dto.BadRequest("Use booking actions for status transitions")
		}
		if in.CancellationReason.Set {
			return dto.BadRequest("cancellation_reason is only valid when cancelling")
		}
		if before.SeriesID != nil {
			parent, e := tx.LockSeries(ctx, *before.SeriesID, repositories.Scope{})
			if e != nil {
				return e
			}
			if !parent.IsActive {
				return dto.Conflict("Series is cancelled or inactive")
			}
		}
		owner := before.UserID
		if in.UserID.Set {
			owner = in.UserID.Value
		}
		if e = tx.LockOwner(ctx, owner); e != nil {
			return relationError(e, "user_id")
		}
		out, e = NewBookingService(tx.Bookings(), tx.Refs()).Update(ctx, id, in, p)
		if e != nil {
			return e
		}
		return tx.Event(ctx, before, out, p.ID, bookinghistory.EventTypeUPDATED, "", time.Now())
	})
	if err != nil {
		return nil, err
	}
	return out.Unwrap(), nil
}
func cancelLocked(ctx context.Context, tx *repositories.BookingSession, before *ent.Booking, scope repositories.Scope, p dto.Principal, reason string, deleted bool) (*ent.Booking, error) {
	if before.Status == booking.StatusCANCELLED && !deleted {
		return before, nil
	}
	if before.Status != booking.StatusCONFIRMED && before.Status != booking.StatusCHECKED_IN && before.Status != booking.StatusCANCELLED {
		return nil, dto.Conflict("Booking is already terminal")
	}
	now := time.Now()
	in := &dto.BookingInput{Status: dto.Present(booking.StatusCANCELLED), CancelledAt: dto.Present(now), CancellationReason: dto.Present(strings.TrimSpace(reason))}
	out, err := tx.Bookings().Update(ctx, before.ID, scope, in, p.ID.String())
	if err != nil {
		return nil, err
	}
	if err = tx.Event(ctx, before, out, p.ID, bookinghistory.EventTypeCANCELLED, reason, now); err != nil {
		return nil, err
	}
	if deleted {
		err = tx.Bookings().Delete(ctx, before.ID, scope, p.ID.String())
	}
	return out, err
}
func (s *BookingWorkflow) Cancel(ctx context.Context, id uuid.UUID, p dto.Principal, reason string) (out *ent.Booking, err error) {
	err = s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		before, e := tx.LockBooking(ctx, id, s.scope(p), nil)
		if e != nil {
			return e
		}
		out, e = cancelLocked(ctx, tx, before, s.scope(p), p, reason, false)
		return e
	})
	if err != nil {
		return nil, err
	}
	return out.Unwrap(), nil
}
func (s *BookingWorkflow) Delete(ctx context.Context, id uuid.UUID, p dto.Principal) error {
	return s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		b, e := tx.LockBooking(ctx, id, s.scope(p), nil)
		if e != nil {
			return e
		}
		_, e = cancelLocked(ctx, tx, b, s.scope(p), p, "Booking deleted", true)
		return e
	})
}
func (s *BookingWorkflow) CheckIn(ctx context.Context, id uuid.UUID, p dto.Principal) (out *ent.Booking, err error) {
	err = s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		before, e := tx.LockBooking(ctx, id, s.scope(p), nil)
		if e != nil {
			return e
		}
		if before.Status == booking.StatusCHECKED_IN {
			out = before
			return nil
		}
		if before.Status != booking.StatusCONFIRMED {
			return dto.Conflict("Only CONFIRMED bookings can check in")
		}
		now := time.Now()
		if now.Before(before.StartsAt) || !now.Before(before.CheckInDeadlineAt) {
			return dto.Conflict("Check-in is outside [starts_at, check_in_deadline_at)")
		}
		out, e = tx.Bookings().Update(ctx, id, s.scope(p), &dto.BookingInput{Status: dto.Present(booking.StatusCHECKED_IN), CheckedInAt: dto.Present(now)}, p.ID.String())
		if e != nil {
			return e
		}
		return tx.Event(ctx, before, out, p.ID, bookinghistory.EventTypeCHECKED_IN, "", now)
	})
	if err != nil {
		return nil, err
	}
	return out.Unwrap(), nil
}
func (s *BookingWorkflow) ListFiltered(ctx context.Context, p dto.Principal, f dto.BookingFilter, limit, offset int) ([]*ent.Booking, int, error) {
	return s.Store.List(ctx, s.scope(p), f, limit, offset)
}
func (s *BookingWorkflow) History(ctx context.Context, id uuid.UUID, p dto.Principal, limit, offset int) ([]*ent.BookingHistory, int, error) {
	return s.Store.History(ctx, id, s.scope(p), limit, offset)
}

type SeriesWorkflow struct {
	*Resource[*ent.BookingSeries, *dto.BookingSeriesInput]
	Store *repositories.BookingWorkflowRepository
}

func NewSeriesWorkflow(store *repositories.BookingWorkflowRepository) *SeriesWorkflow {
	return &SeriesWorkflow{NewBookingSeriesService(repositories.NewBookingSeriesRepository(store.Client), repositories.NewReferences(store.Client)), store}
}
func (s *SeriesWorkflow) Create(ctx context.Context, in *dto.BookingSeriesInput, p dto.Principal) (out *ent.BookingSeries, err error) {
	if e := in.Validate(true); e != nil {
		return nil, dto.BadRequest(e.Error())
	}
	starts, e := recurrenceStarts(in)
	if e != nil {
		return nil, e
	}
	if in.IsActive.Set && !in.IsActive.Value {
		return nil, dto.BadRequest("New series must be active")
	}
	err = s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		if e := tx.LockRooms(ctx, in.RoomID.Value); e != nil {
			return e
		}
		var e error
		if e = tx.LockOwner(ctx, in.UserID.Value); e != nil {
			return relationError(e, "user_id")
		}
		out, e = NewBookingSeriesService(tx.Series(), tx.Refs()).Create(ctx, in, p)
		if e != nil {
			return e
		}
		for _, start := range starts {
			duration := time.Duration(out.DurationMinutes) * time.Minute
			grace := 10 * time.Minute
			if duration <= grace {
				grace = duration - time.Second
			}
			b := &dto.BookingInput{RoomID: dto.Present(out.RoomID), UserID: dto.Present(out.UserID), SeriesID: dto.Present(out.ID), OriginalStartsAt: dto.Present(start), Title: dto.Present(out.Title), StartsAt: dto.Present(start), EndsAt: dto.Present(start.Add(duration)), CheckInDeadlineAt: dto.Present(start.Add(grace))}
			if out.Description != nil {
				b.Description = dto.Present(*out.Description)
			}
			item, e := NewBookingService(tx.Bookings(), tx.Refs()).Create(ctx, b, p)
			if e != nil {
				return e
			}
			item, e = tx.Bookings().Get(ctx, item.ID, s.scope(p))
			if e != nil {
				return e
			}
			if e = tx.Event(ctx, nil, item, p.ID, bookinghistory.EventTypeCREATED, "Recurring occurrence", time.Now()); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out.Unwrap(), nil
}
func (s *SeriesWorkflow) Update(ctx context.Context, id uuid.UUID, in *dto.BookingSeriesInput, p dto.Principal) (out *ent.BookingSeries, err error) {
	if in.UserID.Set && !p.IsAdmin() && in.UserID.Value != p.ID {
		return nil, dto.Forbidden()
	}
	err = s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		before, e := tx.LockSeries(ctx, id, s.scope(p))
		if e != nil {
			return e
		}
		if !before.IsActive {
			return dto.Conflict("Series is inactive; create a new series")
		}
		if in.IsActive.Set || in.RoomID.Set || in.UserID.Set || in.StartsAt.Set || in.DurationMinutes.Set || in.RecurrenceRule.Set || in.Timezone.Set {
			return dto.Conflict("Series schedule/owner is immutable; edit individual bookings or cancel and recreate")
		}
		out, e = NewBookingSeriesService(tx.Series(), tx.Refs()).Update(ctx, id, in, p)
		return e
	})
	if err != nil {
		return nil, err
	}
	return out.Unwrap(), nil
}
func (s *SeriesWorkflow) Delete(ctx context.Context, id uuid.UUID, p dto.Principal) error {
	return s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		if _, e := tx.LockSeries(ctx, id, s.scope(p)); e != nil {
			return e
		}
		return NewBookingSeriesService(tx.Series(), tx.Refs()).Delete(ctx, id, p)
	})
}
func (s *SeriesWorkflow) Cancel(ctx context.Context, id uuid.UUID, p dto.Principal, reason string) (cancelled int, err error) {
	err = s.Store.Atomic(ctx, func(tx *repositories.BookingSession) error {
		if _, e := tx.LockSeries(ctx, id, s.scope(p)); e != nil {
			return e
		}
		rows, e := tx.LockSeriesBookings(ctx, id)
		if e != nil {
			return e
		}
		now := time.Now()
		for _, b := range rows {
			if b.Status != booking.StatusCONFIRMED || b.StartsAt.Before(now) {
				continue
			}
			if _, e = cancelLocked(ctx, tx, b, s.scope(p), p, reason, false); e != nil {
				return e
			}
			cancelled++
		}
		return tx.DisableSeries(ctx, id, s.scope(p), p.ID.String())
	})
	return
}

func (s *BookingWorkflow) Availability(ctx context.Context, f dto.AvailabilityFilter, limit, offset int) ([]*ent.Room, int, error) {
	if !f.EndsAt.After(f.StartsAt) || f.Capacity < 1 {
		return nil, 0, dto.BadRequest("Invalid availability interval or capacity")
	}
	return s.Store.Availability(ctx, f, limit, offset)
}
