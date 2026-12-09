package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/booking"
	"user-management-go/ent/bookinghistory"
	"user-management-go/ent/bookingseries"
	"user-management-go/ent/notification"
	"user-management-go/ent/room"
	"user-management-go/ent/user"
)

type BookingWorkflowRepository struct{ Client *ent.Client }
type BookingSession struct{ Client *ent.Client }

func (r *BookingWorkflowRepository) Atomic(ctx context.Context, fn func(*BookingSession) error) error {
	tx, err := r.Client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(&BookingSession{Client: tx.Client()}); err != nil {
		return err
	}
	return tx.Commit()
}

func bookingScope(q *ent.BookingQuery, scope Scope) *ent.BookingQuery {
	q.Where(booking.DeletedAtIsNil())
	if scope.OwnerID != nil {
		q.Where(booking.UserIDEQ(*scope.OwnerID))
	}
	return q
}
func seriesScope(q *ent.BookingSeriesQuery, scope Scope) *ent.BookingSeriesQuery {
	q.Where(bookingseries.DeletedAtIsNil())
	if scope.OwnerID != nil {
		q.Where(bookingseries.UserIDEQ(*scope.OwnerID))
	}
	return q
}
func (s *BookingSession) LockSeries(ctx context.Context, id uuid.UUID, scope Scope) (*ent.BookingSeries, error) {
	return seriesScope(s.Client.BookingSeries.Query(), scope).Where(bookingseries.IDEQ(id)).ForUpdate().Only(ctx)
}
func (s *BookingSession) LockRooms(ctx context.Context, ids ...uuid.UUID) error {
	// All writers take room locks in UUID order, including moves between rooms.
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	_, err := s.Client.Room.Query().Where(room.IDIn(ids...)).Order(ent.Asc(room.FieldID)).ForUpdate().All(ctx)
	return err
}
func (s *BookingSession) LockBooking(ctx context.Context, id uuid.UUID, scope Scope, newRoom *uuid.UUID) (*ent.Booking, error) {
	initial, err := bookingScope(s.Client.Booking.Query(), scope).Where(booking.IDEQ(id)).Only(ctx)
	if err != nil {
		return nil, err
	}
	if initial.SeriesID != nil {
		if _, err = s.Client.BookingSeries.Query().Where(bookingseries.IDEQ(*initial.SeriesID)).ForUpdate().Only(ctx); err != nil {
			return nil, err
		}
	}
	ids := []uuid.UUID{initial.RoomID}
	if newRoom != nil {
		ids = append(ids, *newRoom)
	}
	if err = s.LockRooms(ctx, ids...); err != nil {
		return nil, err
	}
	current, err := bookingScope(s.Client.Booking.Query(), scope).Where(booking.IDEQ(id)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, err
	}
	if current.RoomID != initial.RoomID || (current.SeriesID == nil) != (initial.SeriesID == nil) || (current.SeriesID != nil && *current.SeriesID != *initial.SeriesID) {
		return nil, dto.Conflict("Booking changed while acquiring locks; retry the request")
	}
	return current, nil
}

// Stabilize owner eligibility until commit while allowing concurrent bookings by that user.
func (s *BookingSession) LockOwner(ctx context.Context, id uuid.UUID) error {
	_, err := s.Client.User.Query().Where(user.IDEQ(id), user.DeletedAtIsNil(), user.IsActiveEQ(true)).ForShare().Only(ctx)
	return err
}

func (s *BookingSession) Bookings() *Repository[*ent.Booking, *dto.BookingInput] {
	return NewBookingRepository(s.Client)
}
func (s *BookingSession) Series() *Repository[*ent.BookingSeries, *dto.BookingSeriesInput] {
	return NewBookingSeriesRepository(s.Client)
}
func (s *BookingSession) Refs() *References { return NewReferences(s.Client) }
func (s *BookingSession) SeriesBookings(ctx context.Context, id uuid.UUID) ([]*ent.Booking, error) {
	return s.Client.Booking.Query().Where(booking.SeriesIDEQ(id), booking.DeletedAtIsNil()).Order(ent.Asc(booking.FieldID)).All(ctx)
}
func (s *BookingSession) LockSeriesBookings(ctx context.Context, id uuid.UUID) ([]*ent.Booking, error) {
	// Series lock prevents inserts/edits; room locks are acquired before booking rows.
	rows, err := s.SeriesBookings(ctx, id)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, b := range rows {
		ids = append(ids, b.RoomID)
	}
	if err = s.LockRooms(ctx, ids...); err != nil {
		return nil, err
	}
	return s.Client.Booking.Query().Where(booking.SeriesIDEQ(id), booking.DeletedAtIsNil()).Order(ent.Asc(booking.FieldID)).ForUpdate().All(ctx)
}
func (s *BookingSession) DisableSeries(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
	q := s.Client.BookingSeries.Update().Where(bookingseries.IDEQ(id), bookingseries.DeletedAtIsNil())
	if scope.OwnerID != nil {
		q.Where(bookingseries.UserIDEQ(*scope.OwnerID))
	}
	_, err := q.SetIsActive(false).SetUpdatedBy(actor).Save(ctx)
	return err
}

func snapshot(b *ent.Booking) map[string]any {
	// Keep audit snapshots free of eagerly loaded user/room entities.
	raw, _ := json.Marshal(b)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	delete(out, "edges")
	return out
}
func (s *BookingSession) Event(ctx context.Context, before, after *ent.Booking, actor uuid.UUID, event bookinghistory.EventType, reason string, now time.Time) error {
	var old map[string]any
	if before != nil {
		old = snapshot(before)
	}
	h, err := s.Client.BookingHistory.Create().SetBookingID(after.ID).SetActorUserID(actor).SetEventType(event).
		SetBeforeData(old).SetAfterData(snapshot(after)).SetReason(reason).SetCreatedBy(actor.String()).SetUpdatedBy(actor.String()).Save(ctx)
	if err != nil {
		return err
	}
	// Cancel stale jobs atomically with every booking revision; SENT rows remain audit evidence.
	_, err = s.Client.Notification.Update().Where(notification.BookingIDEQ(after.ID), notification.StatusIn(notification.StatusPENDING, notification.StatusPROCESSING, notification.StatusFAILED)).
		SetStatus(notification.StatusCANCELLED).ClearLockedUntil().SetUpdatedBy(actor.String()).Save(ctx)
	if err != nil {
		return err
	}
	recipient, err := s.Client.User.Query().Where(user.IDEQ(after.UserID)).Only(ctx)
	if err != nil {
		return err
	}
	if !recipient.IsActive || recipient.DeletedAt != nil {
		return nil
	}
	kind := notification.TypeBOOKING_UPDATED
	if event == bookinghistory.EventTypeCREATED {
		kind = notification.TypeBOOKING_CREATED
	}
	if event == bookinghistory.EventTypeCANCELLED {
		kind = notification.TypeBOOKING_CANCELLED
	}
	enqueue := func(kind notification.Type, at time.Time) error {
		_, err := s.Client.Notification.Create().SetBookingID(after.ID).SetBookingHistoryID(h.ID).SetRecipientUserID(after.UserID).
			SetType(kind).SetRecipientAddress(recipient.Email).SetPayload(snapshot(after)).SetScheduledAt(at).
			SetDeduplicationKey(fmt.Sprintf("%s:%s:%s", h.ID, after.UserID, kind)).SetCreatedBy(actor.String()).SetUpdatedBy(actor.String()).Save(ctx)
		return err
	}
	if err = enqueue(kind, now); err != nil {
		return err
	}
	if after.Status == booking.StatusCONFIRMED {
		reminder := after.StartsAt.Add(-15 * time.Minute)
		if reminder.Before(now) {
			reminder = now
		}
		if reminder.Before(after.StartsAt) {
			return enqueue(notification.TypeBOOKING_REMINDER, reminder)
		}
	}
	return nil
}
func (r *BookingWorkflowRepository) List(ctx context.Context, scope Scope, f dto.BookingFilter, limit, offset int) ([]*ent.Booking, int, error) {
	q := bookingScope(r.Client.Booking.Query(), scope)
	if f.StartsAt != nil {
		q.Where(booking.EndsAtGT(*f.StartsAt))
	}
	if f.EndsAt != nil {
		q.Where(booking.StartsAtLT(*f.EndsAt))
	}
	if f.RoomID != nil {
		q.Where(booking.RoomIDEQ(*f.RoomID))
	}
	if f.Status != nil {
		q.Where(booking.StatusEQ(*f.Status))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.Order(ent.Asc(booking.FieldStartsAt), ent.Asc(booking.FieldID)).Limit(limit).Offset(offset).All(ctx)
	return rows, total, err
}
func (r *BookingWorkflowRepository) Availability(ctx context.Context, f dto.AvailabilityFilter, limit, offset int) ([]*ent.Room, int, error) {
	// Conflict predicates intentionally include reservations of every owner, even soft-deleted rows.
	q := r.Client.Room.Query().Where(room.DeletedAtIsNil(), room.IsActiveEQ(true), room.CapacityGTE(f.Capacity), room.Not(room.HasBookingsWith(
		booking.StatusIn(booking.StatusCONFIRMED, booking.StatusCHECKED_IN), booking.StartsAtLT(f.EndsAt), booking.EndsAtGT(f.StartsAt))))
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.Order(ent.Asc(room.FieldCode)).Limit(limit).Offset(offset).All(ctx)
	return rows, total, err
}
func (r *BookingWorkflowRepository) History(ctx context.Context, id uuid.UUID, scope Scope, limit, offset int) ([]*ent.BookingHistory, int, error) {
	// Authorize the parent in SQL before querying its history.
	if _, err := bookingScope(r.Client.Booking.Query(), scope).Where(booking.IDEQ(id)).Only(ctx); err != nil {
		return nil, 0, err
	}
	q := r.Client.BookingHistory.Query().Where(bookinghistory.BookingIDEQ(id), bookinghistory.DeletedAtIsNil(), bookinghistory.HasBookingWith(booking.DeletedAtIsNil()))
	if scope.OwnerID != nil {
		q.Where(bookinghistory.HasBookingWith(booking.UserIDEQ(*scope.OwnerID)))
	}
	n, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.Order(ent.Asc(bookinghistory.FieldCreatedAt), ent.Asc(bookinghistory.FieldID)).Limit(limit).Offset(offset).All(ctx)
	return rows, n, err
}
