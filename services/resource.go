package services

import (
	"context"
	"github.com/google/uuid"
	"user-management-go/dto"
	"user-management-go/repositories"
)

type Input interface {
	Validate(bool) error
	ActiveProvided() bool
}
type Resource[T any, I Input] struct {
	Repo         *repositories.Repository[T, I]
	ScopeByOwner bool
	AdminList    bool
	AdminCreate  bool
	AdminWrite   bool
	AdminDelete  bool
	Prepare      func(context.Context, I, T, dto.Principal, bool) error
	BeforeDelete func(context.Context, T) error
}

func (s *Resource[T, I]) scope(p dto.Principal) repositories.Scope {
	if s.ScopeByOwner && !p.IsAdmin() {
		return repositories.Scope{OwnerID: &p.ID}
	}
	return repositories.Scope{}
}
func (s *Resource[T, I]) List(ctx context.Context, p dto.Principal, limit, offset int) ([]T, int, error) {
	if s.AdminList && !p.IsAdmin() {
		return nil, 0, dto.Forbidden()
	}
	return s.Repo.List(ctx, s.scope(p), limit, offset)
}
func (s *Resource[T, I]) Get(ctx context.Context, id uuid.UUID, p dto.Principal) (T, error) {
	return s.Repo.Get(ctx, id, s.scope(p))
}
func (s *Resource[T, I]) Create(ctx context.Context, in I, p dto.Principal) (T, error) {
	var zero T
	if (s.AdminCreate || s.AdminWrite) && !p.IsAdmin() {
		return zero, dto.Forbidden()
	}
	if in.ActiveProvided() && !p.IsAdmin() {
		return zero, dto.Forbidden()
	}
	if err := in.Validate(true); err != nil {
		return zero, dto.BadRequest(err.Error())
	}
	if s.Prepare != nil {
		if err := s.Prepare(ctx, in, zero, p, true); err != nil {
			return zero, err
		}
	}
	return s.Repo.Create(ctx, in, p.ID.String())
}
func (s *Resource[T, I]) Update(ctx context.Context, id uuid.UUID, in I, p dto.Principal) (T, error) {
	var zero T
	if s.AdminWrite && !p.IsAdmin() {
		return zero, dto.Forbidden()
	}
	if in.ActiveProvided() && !p.IsAdmin() {
		return zero, dto.Forbidden()
	}
	if err := in.Validate(false); err != nil {
		return zero, dto.BadRequest(err.Error())
	}
	current, err := s.Repo.Get(ctx, id, s.scope(p))
	if err != nil {
		return zero, err
	}
	if s.Prepare != nil {
		if err := s.Prepare(ctx, in, current, p, false); err != nil {
			return zero, err
		}
	}
	return s.Repo.Update(ctx, id, s.scope(p), in, p.ID.String())
}
func (s *Resource[T, I]) Delete(ctx context.Context, id uuid.UUID, p dto.Principal) error {
	if (s.AdminDelete || s.AdminWrite) && !p.IsAdmin() {
		return dto.Forbidden()
	}
	current, err := s.Repo.Get(ctx, id, s.scope(p))
	if err != nil {
		return err
	}
	if s.BeforeDelete != nil {
		if err := s.BeforeDelete(ctx, current); err != nil {
			return err
		}
	}
	return s.Repo.Delete(ctx, id, s.scope(p), p.ID.String())
}
