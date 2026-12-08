package repositories

import (
	"context"
	"github.com/google/uuid"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/booking"
	"user-management-go/ent/predicate"
)

func NewBookingRepository(client *ent.Client) *Repository[*ent.Booking, *dto.BookingInput] {
	predicates := func(scope Scope) []predicate.Booking {
		items := []predicate.Booking{booking.DeletedAtIsNil()}
		if scope.OwnerID != nil {
			items = append(items, booking.UserIDEQ(*scope.OwnerID))
		}
		return items
	}
	filter := func(q *ent.BookingQuery, scope Scope) *ent.BookingQuery { return q.Where(predicates(scope)...) }
	return &Repository[*ent.Booking, *dto.BookingInput]{
		List: func(ctx context.Context, scope Scope, limit, offset int) ([]*ent.Booking, int, error) {
			q := filter(client.Booking.Query(), scope)
			total, err := q.Clone().Count(ctx)
			if err != nil {
				return nil, 0, err
			}
			items, err := q.Order(ent.Desc(booking.FieldCreatedAt), ent.Asc(booking.FieldID)).Limit(limit).Offset(offset).All(ctx)
			return items, total, err
		},
		Get: func(ctx context.Context, id uuid.UUID, scope Scope) (*ent.Booking, error) {
			return filter(client.Booking.Query(), scope).Where(booking.IDEQ(id)).Only(ctx)
		},
		Create: func(ctx context.Context, in *dto.BookingInput, actor string) (*ent.Booking, error) {
			b := client.Booking.Create().SetCreatedBy(actor).SetUpdatedBy(actor)
			if in.RoomID.Set && !in.RoomID.Null {
				b.SetRoomID(in.RoomID.Value)
			}
			if in.UserID.Set && !in.UserID.Null {
				b.SetUserID(in.UserID.Value)
			}
			if in.SeriesID.Set && !in.SeriesID.Null {
				b.SetSeriesID(in.SeriesID.Value)
			}
			if in.OriginalStartsAt.Set && !in.OriginalStartsAt.Null {
				b.SetOriginalStartsAt(in.OriginalStartsAt.Value)
			}
			if in.Title.Set && !in.Title.Null {
				b.SetTitle(in.Title.Value)
			}
			if in.Description.Set && !in.Description.Null {
				b.SetDescription(in.Description.Value)
			}
			if in.StartsAt.Set && !in.StartsAt.Null {
				b.SetStartsAt(in.StartsAt.Value)
			}
			if in.EndsAt.Set && !in.EndsAt.Null {
				b.SetEndsAt(in.EndsAt.Value)
			}
			if in.Status.Set && !in.Status.Null {
				b.SetStatus(in.Status.Value)
			}
			if in.CheckInDeadlineAt.Set && !in.CheckInDeadlineAt.Null {
				b.SetCheckInDeadlineAt(in.CheckInDeadlineAt.Value)
			}
			if in.CheckedInAt.Set && !in.CheckedInAt.Null {
				b.SetCheckedInAt(in.CheckedInAt.Value)
			}
			if in.CancelledAt.Set && !in.CancelledAt.Null {
				b.SetCancelledAt(in.CancelledAt.Value)
			}
			if in.CancellationReason.Set && !in.CancellationReason.Null {
				b.SetCancellationReason(in.CancellationReason.Value)
			}
			if in.ReleasedAt.Set && !in.ReleasedAt.Null {
				b.SetReleasedAt(in.ReleasedAt.Value)
			}
			if in.IsActive.Set && !in.IsActive.Null {
				b.SetIsActive(in.IsActive.Value)
			}
			return b.Save(ctx)
		},
		Update: func(ctx context.Context, id uuid.UUID, scope Scope, in *dto.BookingInput, actor string) (*ent.Booking, error) {
			b := client.Booking.Update().Where(append(predicates(scope), booking.IDEQ(id))...).SetUpdatedBy(actor)
			if in.RoomID.Set {
				b.SetRoomID(in.RoomID.Value)
			}
			if in.UserID.Set {
				b.SetUserID(in.UserID.Value)
			}
			if in.SeriesID.Set {
				if in.SeriesID.Null {
					b.ClearSeriesID()
				} else {
					b.SetSeriesID(in.SeriesID.Value)
				}
			}
			if in.OriginalStartsAt.Set {
				if in.OriginalStartsAt.Null {
					b.ClearOriginalStartsAt()
				} else {
					b.SetOriginalStartsAt(in.OriginalStartsAt.Value)
				}
			}
			if in.Title.Set {
				b.SetTitle(in.Title.Value)
			}
			if in.Description.Set {
				if in.Description.Null {
					b.ClearDescription()
				} else {
					b.SetDescription(in.Description.Value)
				}
			}
			if in.StartsAt.Set {
				b.SetStartsAt(in.StartsAt.Value)
			}
			if in.EndsAt.Set {
				b.SetEndsAt(in.EndsAt.Value)
			}
			if in.Status.Set {
				b.SetStatus(in.Status.Value)
			}
			if in.CheckInDeadlineAt.Set {
				b.SetCheckInDeadlineAt(in.CheckInDeadlineAt.Value)
			}
			if in.CheckedInAt.Set {
				if in.CheckedInAt.Null {
					b.ClearCheckedInAt()
				} else {
					b.SetCheckedInAt(in.CheckedInAt.Value)
				}
			}
			if in.CancelledAt.Set {
				if in.CancelledAt.Null {
					b.ClearCancelledAt()
				} else {
					b.SetCancelledAt(in.CancelledAt.Value)
				}
			}
			if in.CancellationReason.Set {
				if in.CancellationReason.Null {
					b.ClearCancellationReason()
				} else {
					b.SetCancellationReason(in.CancellationReason.Value)
				}
			}
			if in.ReleasedAt.Set {
				if in.ReleasedAt.Null {
					b.ClearReleasedAt()
				} else {
					b.SetReleasedAt(in.ReleasedAt.Value)
				}
			}
			if in.IsActive.Set {
				b.SetIsActive(in.IsActive.Value)
			}
			count, err := b.Save(ctx)
			if err != nil {
				return nil, err
			}
			if count == 0 {
				return nil, &ent.NotFoundError{}
			}
			return filter(client.Booking.Query(), scope).Where(booking.IDEQ(id)).Only(ctx)
		},
		Delete: func(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
			b := client.Booking.Update().Where(append(predicates(scope), booking.IDEQ(id))...).SetDeletedAt(time.Now()).SetIsActive(false).SetUpdatedBy(actor)
			b.SetStatus(booking.StatusCANCELLED).SetCancelledAt(time.Now())
			count, err := b.Save(ctx)
			if err != nil {
				return err
			}
			if count == 0 {
				return &ent.NotFoundError{}
			}
			return nil
		},
	}
}
