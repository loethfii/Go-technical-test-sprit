package repositories

import (
	"context"
	"github.com/google/uuid"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/predicate"
	"user-management-go/ent/user"
)

func NewUserRepository(client *ent.Client) *Repository[*ent.User, *dto.UserInput] {
	predicates := func(scope Scope) []predicate.User {
		items := []predicate.User{user.DeletedAtIsNil()}
		if scope.OwnerID != nil {
			items = append(items, user.IDEQ(*scope.OwnerID))
		}
		return items
	}
	filter := func(q *ent.UserQuery, scope Scope) *ent.UserQuery { return q.Where(predicates(scope)...) }
	return &Repository[*ent.User, *dto.UserInput]{
		List: func(ctx context.Context, scope Scope, limit, offset int) ([]*ent.User, int, error) {
			q := filter(client.User.Query(), scope)
			total, err := q.Clone().Count(ctx)
			if err != nil {
				return nil, 0, err
			}
			items, err := q.Order(ent.Desc(user.FieldCreatedAt), ent.Asc(user.FieldID)).Limit(limit).Offset(offset).All(ctx)
			return items, total, err
		},
		Get: func(ctx context.Context, id uuid.UUID, scope Scope) (*ent.User, error) {
			return filter(client.User.Query(), scope).Where(user.IDEQ(id)).Only(ctx)
		},
		Create: func(ctx context.Context, in *dto.UserInput, actor string) (*ent.User, error) {
			b := client.User.Create().SetCreatedBy(actor).SetUpdatedBy(actor)
			if in.FullName.Set && !in.FullName.Null {
				b.SetFullName(in.FullName.Value)
			}
			if in.Email.Set && !in.Email.Null {
				b.SetEmail(in.Email.Value)
			}
			if in.Password.Set && !in.Password.Null {
				b.SetPasswordHash(in.Password.Value)
			}
			if in.Role.Set && !in.Role.Null {
				b.SetRole(in.Role.Value)
			}
			if in.IsActive.Set && !in.IsActive.Null {
				b.SetIsActive(in.IsActive.Value)
			}
			return b.Save(ctx)
		},
		Update: func(ctx context.Context, id uuid.UUID, scope Scope, in *dto.UserInput, actor string) (*ent.User, error) {
			b := client.User.Update().Where(append(predicates(scope), user.IDEQ(id))...).SetUpdatedBy(actor)
			if in.FullName.Set {
				b.SetFullName(in.FullName.Value)
			}
			if in.Email.Set {
				b.SetEmail(in.Email.Value)
			}
			if in.Password.Set {
				b.SetPasswordHash(in.Password.Value)
			}
			if in.Role.Set {
				b.SetRole(in.Role.Value)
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
			return filter(client.User.Query(), scope).Where(user.IDEQ(id)).Only(ctx)
		},
		Delete: func(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
			b := client.User.Update().Where(append(predicates(scope), user.IDEQ(id))...).SetDeletedAt(time.Now()).SetIsActive(false).SetUpdatedBy(actor)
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
