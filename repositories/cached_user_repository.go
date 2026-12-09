package repositories

import (
	"context"
	"log"

	"github.com/google/uuid"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/ent/user"
)

// Lock the row so concurrent email edits invalidate the actual old/new addresses,
// not addresses captured by a service read before the mutation's transaction.
func NewCachedUserRepository(client *ent.Client, cache *AuthMeCache) *Repository[*ent.User, *dto.UserInput] {
	repo := NewUserRepository(client)
	if cache == nil {
		return repo
	}
	lock := func(ctx context.Context, tx *ent.Tx, id uuid.UUID, scope Scope) (*ent.User, error) {
		q := tx.User.Query().Where(user.IDEQ(id), user.DeletedAtIsNil())
		if scope.OwnerID != nil {
			q.Where(user.IDEQ(*scope.OwnerID))
		}
		return q.ForUpdate().Only(ctx)
	}
	invalidate := func(ctx context.Context, emails ...string) {
		if err := cache.Invalidate(ctx, emails...); err != nil {
			log.Printf("auth/me cache invalidation unavailable: %T", err)
		}
	}
	repo.Update = func(ctx context.Context, id uuid.UUID, scope Scope, in *dto.UserInput, actor string) (*ent.User, error) {
		tx, err := client.Tx(ctx)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		before, err := lock(ctx, tx, id, scope)
		if err != nil {
			return nil, err
		}
		after, err := NewUserRepository(tx.Client()).Update(ctx, id, scope, in, actor)
		if err != nil {
			return nil, err
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		invalidate(ctx, before.Email, after.Email)
		return after.Unwrap(), nil
	}
	repo.Delete = func(ctx context.Context, id uuid.UUID, scope Scope, actor string) error {
		tx, err := client.Tx(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		before, err := lock(ctx, tx, id, scope)
		if err != nil {
			return err
		}
		if err = NewUserRepository(tx.Client()).Delete(ctx, id, scope, actor); err != nil {
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
		invalidate(ctx, before.Email)
		return nil
	}
	return repo
}
