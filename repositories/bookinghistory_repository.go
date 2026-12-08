package repositories

import (
	"context"
	"github.com/google/uuid"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/booking"
	"user-management-go/ent/bookinghistory"
	"user-management-go/ent/predicate"
)

func NewBookingHistoryRepository(client *ent.Client) *Repository[*ent.BookingHistory, *dto.BookingHistoryInput] {
	predicates := func(scope Scope) []predicate.BookingHistory {
		items := []predicate.BookingHistory{bookinghistory.DeletedAtIsNil()}
		if scope.OwnerID != nil {
			items = append(items, bookinghistory.HasBookingWith(booking.UserIDEQ(*scope.OwnerID), booking.DeletedAtIsNil()))
		}
		return items
	}
	filter := func(q *ent.BookingHistoryQuery, scope Scope) *ent.BookingHistoryQuery {
		return q.Where(predicates(scope)...)
	}
	return &Repository[*ent.BookingHistory, *dto.BookingHistoryInput]{
		List: func(ctx context.Context, scope Scope, limit, offset int) ([]*ent.BookingHistory, int, error) {
			q := filter(client.BookingHistory.Query(), scope)
			total, err := q.Clone().Count(ctx)
			if err != nil {
				return nil, 0, err
			}
			items, err := q.Order(ent.Desc(bookinghistory.FieldCreatedAt), ent.Asc(bookinghistory.FieldID)).Limit(limit).Offset(offset).All(ctx)
			return items, total, err
		},
		Get: func(ctx context.Context, id uuid.UUID, scope Scope) (*ent.BookingHistory, error) {
			return filter(client.BookingHistory.Query(), scope).Where(bookinghistory.IDEQ(id)).Only(ctx)
		},
		Create: func(ctx context.Context, in *dto.BookingHistoryInput, actor string) (*ent.BookingHistory, error) {
			b := client.BookingHistory.Create().SetCreatedBy(actor).SetUpdatedBy(actor)
			if in.BookingID.Set && !in.BookingID.Null {
				b.SetBookingID(in.BookingID.Value)
			}
			if in.ActorUserID.Set && !in.ActorUserID.Null {
				b.SetActorUserID(in.ActorUserID.Value)
			}
			if in.EventType.Set && !in.EventType.Null {
				b.SetEventType(in.EventType.Value)
			}
			if in.BeforeData.Set && !in.BeforeData.Null {
				b.SetBeforeData(in.BeforeData.Value)
			}
			if in.AfterData.Set && !in.AfterData.Null {
				b.SetAfterData(in.AfterData.Value)
			}
			if in.Reason.Set && !in.Reason.Null {
				b.SetReason(in.Reason.Value)
			}
			if in.IsActive.Set && !in.IsActive.Null {
				b.SetIsActive(in.IsActive.Value)
			}
			return b.Save(ctx)
		},
		Update: func(ctx context.Context, id uuid.UUID, scope Scope, in *dto.BookingHistoryInput, actor string) (*ent.BookingHistory, error) {
			b := client.BookingHistory.Update().Where(append(predicates(scope), bookinghistory.IDEQ(id))...).SetUpdatedBy(actor)
			if in.BookingID.Set {
				b.SetBookingID(in.BookingID.Value)
			}
			if in.ActorUserID.Set {
				if in.ActorUserID.Null {
					b.ClearActorUserID()
				} else {
					b.SetActorUserID(in.ActorUserID.Value)
				}
			}
			if in.EventType.Set {
				b.SetEventType(in.EventType.Value)
			}
			if in.BeforeData.Set {
				if in.BeforeData.Null {
					b.ClearBeforeData()
				} else {
					b.SetBeforeData(in.BeforeData.Value)
				}
			}
			if in.AfterData.Set {
				b.SetAfterData(in.AfterData.Value)
			}
			if in.Reason.Set {
				if in.Reason.Null {
					b.ClearReason()
				} else {
					b.SetReason(in.Reason.Value)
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
			return filter(client.BookingHistory.Query(), scope).Where(bookinghistory.IDEQ(id)).Only(ctx)
		},
		Delete: func(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
			b := client.BookingHistory.Update().Where(append(predicates(scope), bookinghistory.IDEQ(id))...).SetDeletedAt(time.Now()).SetIsActive(false).SetUpdatedBy(actor)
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
