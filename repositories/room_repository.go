package repositories

import (
	"context"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/predicate"
	"user-management-go/ent/room"

	"github.com/google/uuid"
)

func NewRoomRepository(client *ent.Client) *Repository[*ent.Room, *dto.RoomInput] {
	predicates := func(scope Scope) []predicate.Room {
		items := []predicate.Room{room.DeletedAtIsNil()}
		return items
	}
	filter := func(q *ent.RoomQuery, scope Scope) *ent.RoomQuery { return q.Where(predicates(scope)...) }
	return &Repository[*ent.Room, *dto.RoomInput]{
		List: func(ctx context.Context, scope Scope, limit, offset int) ([]*ent.Room, int, error) {
			q := filter(client.Room.Query(), scope)
			total, err := q.Clone().Count(ctx)
			if err != nil {
				return nil, 0, err
			}
			items, err := q.Order(ent.Desc(room.FieldCreatedAt), ent.Asc(room.FieldID)).Limit(limit).Offset(offset).All(ctx)
			return items, total, err
		},
		Get: func(ctx context.Context, id uuid.UUID, scope Scope) (*ent.Room, error) {
			return filter(client.Room.Query(), scope).Where(room.IDEQ(id)).Only(ctx)
		},
		Create: func(ctx context.Context, in *dto.RoomInput, actor string) (*ent.Room, error) {
			b := client.Room.Create().SetCreatedBy(actor).SetUpdatedBy(actor)
			if in.Code.Set && !in.Code.Null {
				b.SetCode(in.Code.Value)
			}
			if in.Name.Set && !in.Name.Null {
				b.SetName(in.Name.Value)
			}
			if in.Location.Set && !in.Location.Null {
				b.SetLocation(in.Location.Value)
			}
			if in.Capacity.Set && !in.Capacity.Null {
				b.SetCapacity(in.Capacity.Value)
			}
			if in.Description.Set && !in.Description.Null {
				b.SetDescription(in.Description.Value)
			}
			if in.IsActive.Set && !in.IsActive.Null {
				b.SetIsActive(in.IsActive.Value)
			}
			return b.Save(ctx)
		},
		Update: func(ctx context.Context, id uuid.UUID, scope Scope, in *dto.RoomInput, actor string) (*ent.Room, error) {
			b := client.Room.Update().Where(append(predicates(scope), room.IDEQ(id))...).SetUpdatedBy(actor)
			if in.Code.Set {
				b.SetCode(in.Code.Value)
			}
			if in.Name.Set {
				b.SetName(in.Name.Value)
			}
			if in.Location.Set {
				b.SetLocation(in.Location.Value)
			}
			if in.Capacity.Set {
				b.SetCapacity(in.Capacity.Value)
			}
			if in.Description.Set {
				if in.Description.Null {
					b.ClearDescription()
				} else {
					b.SetDescription(in.Description.Value)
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
			return filter(client.Room.Query(), scope).Where(room.IDEQ(id)).Only(ctx)
		},
		Delete: func(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
			b := client.Room.Update().Where(append(predicates(scope), room.IDEQ(id))...).SetDeletedAt(time.Now()).SetIsActive(false).SetUpdatedBy(actor)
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
