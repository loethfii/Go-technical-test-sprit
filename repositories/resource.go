package repositories

import (
	"context"
	"github.com/google/uuid"
)

// Scope is applied in SQL, including updates/deletes, to avoid ownership check races.
type Scope struct{ OwnerID *uuid.UUID }
type Repository[T any, I any] struct {
	List   func(context.Context, Scope, int, int) ([]T, int, error)
	Get    func(context.Context, uuid.UUID, Scope) (T, error)
	Create func(context.Context, I, string) (T, error)
	Update func(context.Context, uuid.UUID, Scope, I, string) (T, error)
	Delete func(context.Context, uuid.UUID, Scope, string) error
}
