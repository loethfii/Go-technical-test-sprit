package repositories

import (
	"context"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/bookingseries"
	"user-management-go/ent/predicate"

	"github.com/google/uuid"
)

func NewBookingSeriesRepository(client *ent.Client) *Repository[*ent.BookingSeries, *dto.BookingSeriesInput] {
	predicates := func(scope Scope) []predicate.BookingSeries {
		items := []predicate.BookingSeries{bookingseries.DeletedAtIsNil()}
		if scope.OwnerID != nil {
			items = append(items, bookingseries.UserIDEQ(*scope.OwnerID))
		}
		return items
	}
	filter := func(q *ent.BookingSeriesQuery, scope Scope) *ent.BookingSeriesQuery {
		return q.Where(predicates(scope)...)
	}
	return &Repository[*ent.BookingSeries, *dto.BookingSeriesInput]{
		List: func(ctx context.Context, scope Scope, limit, offset int) ([]*ent.BookingSeries, int, error) {
			q := filter(client.BookingSeries.Query(), scope)
			total, err := q.Clone().Count(ctx)
			if err != nil {
				return nil, 0, err
			}
			items, err := q.WithRoom().WithUser().Order(ent.Desc(bookingseries.FieldCreatedAt), ent.Asc(bookingseries.FieldID)).Limit(limit).Offset(offset).All(ctx)
			return items, total, err
		},
		Get: func(ctx context.Context, id uuid.UUID, scope Scope) (*ent.BookingSeries, error) {
			return filter(client.BookingSeries.Query(), scope).Where(bookingseries.IDEQ(id)).Only(ctx)
		},
		Create: func(ctx context.Context, in *dto.BookingSeriesInput, actor string) (*ent.BookingSeries, error) {
			b := client.BookingSeries.Create().SetCreatedBy(actor).SetUpdatedBy(actor)
			if in.RoomID.Set && !in.RoomID.Null {
				b.SetRoomID(in.RoomID.Value)
			}
			if in.UserID.Set && !in.UserID.Null {
				b.SetUserID(in.UserID.Value)
			}
			if in.Title.Set && !in.Title.Null {
				b.SetTitle(in.Title.Value)
			}
			if in.Description.Set && !in.Description.Null {
				b.SetDescription(in.Description.Value)
			}
			if in.Timezone.Set && !in.Timezone.Null {
				b.SetTimezone(in.Timezone.Value)
			}
			if in.StartsAt.Set && !in.StartsAt.Null {
				b.SetStartsAt(in.StartsAt.Value)
			}
			if in.DurationMinutes.Set && !in.DurationMinutes.Null {
				b.SetDurationMinutes(in.DurationMinutes.Value)
			}
			if in.RecurrenceRule.Set && !in.RecurrenceRule.Null {
				b.SetRecurrenceRule(in.RecurrenceRule.Value)
			}
			if in.IsActive.Set && !in.IsActive.Null {
				b.SetIsActive(in.IsActive.Value)
			}
			return b.Save(ctx)
		},
		Update: func(ctx context.Context, id uuid.UUID, scope Scope, in *dto.BookingSeriesInput, actor string) (*ent.BookingSeries, error) {
			b := client.BookingSeries.Update().Where(append(predicates(scope), bookingseries.IDEQ(id))...).SetUpdatedBy(actor)
			if in.RoomID.Set {
				b.SetRoomID(in.RoomID.Value)
			}
			if in.UserID.Set {
				b.SetUserID(in.UserID.Value)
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
			if in.Timezone.Set {
				b.SetTimezone(in.Timezone.Value)
			}
			if in.StartsAt.Set {
				b.SetStartsAt(in.StartsAt.Value)
			}
			if in.DurationMinutes.Set {
				b.SetDurationMinutes(in.DurationMinutes.Value)
			}
			if in.RecurrenceRule.Set {
				b.SetRecurrenceRule(in.RecurrenceRule.Value)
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
			return filter(client.BookingSeries.Query(), scope).Where(bookingseries.IDEQ(id)).Only(ctx)
		},
		Delete: func(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
			b := client.BookingSeries.Update().Where(append(predicates(scope), bookingseries.IDEQ(id))...).SetDeletedAt(time.Now()).SetIsActive(false).SetUpdatedBy(actor)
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
