package services

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"time"

	"user-management-go/dto"
	"user-management-go/ent"
)

func (s *AuthService) Me(ctx context.Context, account *ent.User, expires time.Time) (json.RawMessage, error) {
	if account == nil || !expires.After(time.Now()) {
		return nil, dto.Unauthorized()
	}
	// PostgreSQL authentication already supplied the authoritative current account.
	// Compare the complete safe JSON: a late cache fill or failed DEL cannot make
	// the next request return stale role/profile data, even after direct DB edits.
	fresh, err := json.Marshal(account)
	if err != nil {
		return nil, err
	}
	if s.MeCache == nil {
		return fresh, nil
	}
	cached, hit, err := s.MeCache.Get(ctx, account.Email, expires)
	if err != nil {
		log.Printf("auth/me cache read unavailable: %T", err)
		return fresh, nil
	}
	if hit && bytes.Equal(cached, fresh) {
		return json.RawMessage(cached), nil
	}
	if err = s.MeCache.Set(ctx, account.Email, fresh, expires); err != nil {
		log.Printf("auth/me cache write unavailable: %T", err)
	}
	return json.RawMessage(fresh), nil
}
