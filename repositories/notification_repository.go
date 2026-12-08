package repositories

import (
	"context"
	"github.com/google/uuid"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/notification"
	"user-management-go/ent/predicate"
)

func NewNotificationRepository(client *ent.Client) *Repository[*ent.Notification, *dto.NotificationInput] {
	predicates := func(scope Scope) []predicate.Notification {
		items := []predicate.Notification{notification.DeletedAtIsNil()}
		if scope.OwnerID != nil {
			items = append(items, notification.RecipientUserIDEQ(*scope.OwnerID))
		}
		return items
	}
	filter := func(q *ent.NotificationQuery, scope Scope) *ent.NotificationQuery {
		return q.Where(predicates(scope)...)
	}
	return &Repository[*ent.Notification, *dto.NotificationInput]{
		List: func(ctx context.Context, scope Scope, limit, offset int) ([]*ent.Notification, int, error) {
			q := filter(client.Notification.Query(), scope)
			total, err := q.Clone().Count(ctx)
			if err != nil {
				return nil, 0, err
			}
			items, err := q.Order(ent.Desc(notification.FieldCreatedAt), ent.Asc(notification.FieldID)).Limit(limit).Offset(offset).All(ctx)
			return items, total, err
		},
		Get: func(ctx context.Context, id uuid.UUID, scope Scope) (*ent.Notification, error) {
			return filter(client.Notification.Query(), scope).Where(notification.IDEQ(id)).Only(ctx)
		},
		Create: func(ctx context.Context, in *dto.NotificationInput, actor string) (*ent.Notification, error) {
			b := client.Notification.Create().SetCreatedBy(actor).SetUpdatedBy(actor)
			if in.BookingID.Set && !in.BookingID.Null {
				b.SetBookingID(in.BookingID.Value)
			}
			if in.BookingHistoryID.Set && !in.BookingHistoryID.Null {
				b.SetBookingHistoryID(in.BookingHistoryID.Value)
			}
			if in.RecipientUserID.Set && !in.RecipientUserID.Null {
				b.SetRecipientUserID(in.RecipientUserID.Value)
			}
			if in.Type.Set && !in.Type.Null {
				b.SetType(in.Type.Value)
			}
			if in.Channel.Set && !in.Channel.Null {
				b.SetChannel(in.Channel.Value)
			}
			if in.RecipientAddress.Set && !in.RecipientAddress.Null {
				b.SetRecipientAddress(in.RecipientAddress.Value)
			}
			if in.Payload.Set && !in.Payload.Null {
				b.SetPayload(in.Payload.Value)
			}
			if in.Status.Set && !in.Status.Null {
				b.SetStatus(in.Status.Value)
			}
			if in.ScheduledAt.Set && !in.ScheduledAt.Null {
				b.SetScheduledAt(in.ScheduledAt.Value)
			}
			if in.SentAt.Set && !in.SentAt.Null {
				b.SetSentAt(in.SentAt.Value)
			}
			if in.Attempts.Set && !in.Attempts.Null {
				b.SetAttempts(in.Attempts.Value)
			}
			if in.LockedUntil.Set && !in.LockedUntil.Null {
				b.SetLockedUntil(in.LockedUntil.Value)
			}
			if in.LastError.Set && !in.LastError.Null {
				b.SetLastError(in.LastError.Value)
			}
			if in.DeduplicationKey.Set && !in.DeduplicationKey.Null {
				b.SetDeduplicationKey(in.DeduplicationKey.Value)
			}
			if in.IsActive.Set && !in.IsActive.Null {
				b.SetIsActive(in.IsActive.Value)
			}
			return b.Save(ctx)
		},
		Update: func(ctx context.Context, id uuid.UUID, scope Scope, in *dto.NotificationInput, actor string) (*ent.Notification, error) {
			b := client.Notification.Update().Where(append(predicates(scope), notification.IDEQ(id))...).SetUpdatedBy(actor)
			if in.BookingID.Set {
				b.SetBookingID(in.BookingID.Value)
			}
			if in.BookingHistoryID.Set {
				b.SetBookingHistoryID(in.BookingHistoryID.Value)
			}
			if in.RecipientUserID.Set {
				b.SetRecipientUserID(in.RecipientUserID.Value)
			}
			if in.Type.Set {
				b.SetType(in.Type.Value)
			}
			if in.Channel.Set {
				b.SetChannel(in.Channel.Value)
			}
			if in.RecipientAddress.Set {
				b.SetRecipientAddress(in.RecipientAddress.Value)
			}
			if in.Payload.Set {
				b.SetPayload(in.Payload.Value)
			}
			if in.Status.Set {
				b.SetStatus(in.Status.Value)
			}
			if in.ScheduledAt.Set {
				b.SetScheduledAt(in.ScheduledAt.Value)
			}
			if in.SentAt.Set {
				if in.SentAt.Null {
					b.ClearSentAt()
				} else {
					b.SetSentAt(in.SentAt.Value)
				}
			}
			if in.Attempts.Set {
				b.SetAttempts(in.Attempts.Value)
			}
			if in.LockedUntil.Set {
				if in.LockedUntil.Null {
					b.ClearLockedUntil()
				} else {
					b.SetLockedUntil(in.LockedUntil.Value)
				}
			}
			if in.LastError.Set {
				if in.LastError.Null {
					b.ClearLastError()
				} else {
					b.SetLastError(in.LastError.Value)
				}
			}
			if in.DeduplicationKey.Set {
				b.SetDeduplicationKey(in.DeduplicationKey.Value)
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
			return filter(client.Notification.Query(), scope).Where(notification.IDEQ(id)).Only(ctx)
		},
		Delete: func(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
			b := client.Notification.Update().Where(append(predicates(scope), notification.IDEQ(id))...).SetDeletedAt(time.Now()).SetIsActive(false).SetUpdatedBy(actor)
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
