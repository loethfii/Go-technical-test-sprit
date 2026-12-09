package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"user-management-go/dto"
	"user-management-go/handlers"
	"user-management-go/repositories"
	"user-management-go/routes"
	"user-management-go/services"
)

type authCacheHook struct{ scripts atomic.Int64 }

func (h *authCacheHook) DialHook(next redis.DialHook) redis.DialHook { return next }
func (h *authCacheHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}
func (h *authCacheHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		if cmd.Name() == "eval" || cmd.Name() == "evalsha" {
			h.scripts.Add(1)
		}
		return next(ctx, cmd)
	}
}
func newAuthCacheFixture(t *testing.T) (*bookingFixture, *redis.Client, string, *authCacheHook) {
	t.Helper()
	addr := os.Getenv("TEST_AUTH_CACHE_REDIS_ADDR")
	if addr == "" {
		t.Skip("Set TEST_AUTH_CACHE_REDIS_ADDR to a disposable loopback Redis; tests write unique auth keys in DB 0")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil || (host != "localhost" && (net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback())) {
		t.Fatal("Auth cache tests require disposable loopback Redis")
	}
	f := newBookingFixture(t)
	ctx := context.Background()
	email := "cache-" + uuid.NewString() + "@example.com"
	if _, err = f.client.User.UpdateOneID(f.owner.ID).SetEmail(email).Save(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = f.client.User.UpdateOneID(f.other.ID).SetEmail("other-" + email).Save(ctx); err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(&redis.Options{Addr: addr, DB: 0, MaxRetries: -1, ContextTimeoutEnabled: true, DialTimeout: 500 * time.Millisecond, ReadTimeout: 500 * time.Millisecond, WriteTimeout: 500 * time.Millisecond})
	t.Cleanup(func() {
		client.Del(context.Background(), repositories.AuthMeKey(email), repositories.AuthMeKey("new-"+email), repositories.AuthMeKey("other-"+email))
		client.Close()
	})
	if err = client.Ping(ctx).Err(); err != nil {
		t.Fatal("cannot connect to disposable Redis")
	}
	hook := &authCacheHook{}
	client.AddHook(hook)
	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler})
	config := services.AuthConfig{Secret: []byte("workflow-secret-test-at-least-32-bytes"), TTL: time.Hour, Issuer: "test"}
	routes.SetupRoutes(app, f.client, config, client)
	f.app = app
	return f, client, email, hook
}
func profile(t *testing.T, r apiResponse) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(r.Data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func TestAuthMeCacheFillHitAndUserInvalidation(t *testing.T) {
	f, client, email, hook := newAuthCacheFixture(t)
	ctx := context.Background()
	key := repositories.AuthMeKey(email)
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
	raw, err := client.Get(ctx, key).Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(raw) || bytes.Contains(raw, []byte("password_hash")) || bytes.Contains(raw, []byte("access_token")) {
		t.Fatal("unsafe cache payload")
	}
	ttl1, err := client.PTTL(ctx, key).Result()
	if err != nil || ttl1 <= 0 || ttl1 > time.Hour {
		t.Fatal("invalid token-bound TTL", ttl1, err)
	}
	calls := hook.scripts.Load()
	result := f.request(t, "GET", "/auth/me", f.token, nil, 200)
	if hook.scripts.Load()-calls != 1 {
		t.Fatal("second auth/me request did not use cache hit")
	}
	if !bytes.Equal(result.Data, raw) {
		t.Fatal("cache hit changed response contract")
	}
	ttl2, _ := client.PTTL(ctx, key).Result()
	if ttl2 > ttl1 {
		t.Fatal("cache hit extended session expiry")
	}
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.otherToken, map[string]any{"full_name": "Not allowed"}, 404)
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.token, map[string]any{"email": "other-" + email}, 409)
	if n, _ := client.Exists(ctx, key).Result(); n != 1 {
		t.Fatal("failed/unauthorized update invalidated valid cache")
	}
	// Updating any field deletes the cache, not only email changes.
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.token, map[string]any{"full_name": "Updated owner"}, 200)
	if n, _ := client.Exists(ctx, key).Result(); n != 0 {
		t.Fatal("profile update did not invalidate cache")
	}
	result = f.request(t, "GET", "/auth/me", f.token, nil, 200)
	if profile(t, result)["full_name"] != "Updated owner" {
		t.Fatal("stale name returned")
	}
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.token, map[string]any{"password": "NewCachePass123!"}, 200)
	if n, _ := client.Exists(ctx, key).Result(); n != 0 {
		t.Fatal("password edit left cache populated")
	}
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
	// Both old and new email keys are removed, including a previously populated destination.
	newEmail := "new-" + email
	newKey := repositories.AuthMeKey(newEmail)
	if err = client.Set(ctx, newKey, `{"stale":true}`, time.Hour).Err(); err != nil {
		t.Fatal(err)
	}
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.token, map[string]any{"email": newEmail}, 200)
	if n, _ := client.Exists(ctx, key, newKey).Result(); n != 0 {
		t.Fatal("email edit left old/new cache keys")
	}
	if got := profile(t, f.request(t, "GET", "/auth/me", f.token, nil, 200))["email"]; got != newEmail {
		t.Fatal("new email not reflected")
	}
	// Cache is per email; another authenticated user cannot receive this profile.
	other := profile(t, f.request(t, "GET", "/auth/me", f.otherToken, nil, 200))
	if other["id"] != f.other.ID.String() {
		t.Fatal("shared auth cache leaked another user")
	}

}
func TestAuthMeExpiryAndMultiSessionTTL(t *testing.T) {
	f, client, email, _ := newAuthCacheFixture(t)
	ctx := context.Background()
	key := repositories.AuthMeKey(email)
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
	expiry := time.Now().UTC().Truncate(time.Second).Add(2 * time.Second)
	claims := jwt.RegisteredClaims{Subject: f.owner.ID.String(), Issuer: "test", IssuedAt: jwt.NewNumericDate(time.Now().Add(-time.Second)), ExpiresAt: jwt.NewNumericDate(expiry)}
	short, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("workflow-secret-test-at-least-32-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	f.request(t, "GET", "/auth/me", short, nil, 200)
	ttl, _ := client.PTTL(ctx, key).Result()
	if ttl <= 0 || ttl > 2*time.Second {
		t.Fatal("short session did not cap shared TTL", ttl)
	}
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
	ttl2, _ := client.PTTL(ctx, key).Result()
	if ttl2 > ttl {
		t.Fatal("longer session extended existing shared TTL")
	}
	time.Sleep(time.Until(expiry.Add(50 * time.Millisecond)))
	if n, _ := client.Exists(ctx, key).Result(); n != 0 {
		t.Fatal("cache remained after token expiry")
	}
	f.request(t, "GET", "/auth/me", short, nil, 401)
	if n, _ := client.Exists(ctx, key).Result(); n != 0 {
		t.Fatal("expired token repopulated cache")
	}
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
}
func TestAuthMeStaleCacheAndRedisFailure(t *testing.T) {
	f, client, email, _ := newAuthCacheFixture(t)
	ctx := context.Background()
	key := repositories.AuthMeKey(email)
	old := f.request(t, "GET", "/auth/me", f.token, nil, 200).Data
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.token, map[string]any{"full_name": "Fresh name"}, 200)
	// Simulate an old request filling Redis after PATCH's DEL, or an invalidation failure.
	if err := client.Set(ctx, key, []byte(old), time.Hour).Err(); err != nil {
		t.Fatal(err)
	}
	if got := profile(t, f.request(t, "GET", "/auth/me", f.token, nil, 200))["full_name"]; got != "Fresh name" {
		t.Fatal("late cache fill exposed stale profile")
	}
	// Malformed or foreign cached JSON must also be discarded.
	client.Set(ctx, key, `{"id":"foreign","role":"ADMIN","password_hash":"bad"}`, time.Hour)
	response := f.request(t, "GET", "/auth/me", f.token, nil, 200)
	if bytes.Contains(response.Data, []byte("password_hash")) || profile(t, response)["id"] != f.owner.ID.String() {
		t.Fatal("untrusted cache used without validation")
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.token, map[string]any{"full_name": "Database fallback"}, 200)
	if got := profile(t, f.request(t, "GET", "/auth/me", f.token, nil, 200))["full_name"]; got != "Database fallback" {
		t.Fatal("Redis failure broke fresh profile fallback")
	}
}
func TestAuthMeAdminEditDisableAndDelete(t *testing.T) {
	f, client, email, _ := newAuthCacheFixture(t)
	ctx := context.Background()
	key := repositories.AuthMeKey(email)
	if _, err := f.client.User.UpdateOneID(f.other.ID).SetRole("ADMIN").Save(ctx); err != nil {
		t.Fatal(err)
	}
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.otherToken, map[string]any{"role": "ADMIN"}, 200)
	if n, _ := client.Exists(ctx, key).Result(); n != 0 {
		t.Fatal("admin update did not invalidate target profile")
	}
	if got := profile(t, f.request(t, "GET", "/auth/me", f.token, nil, 200))["role"]; got != "ADMIN" {
		t.Fatal("stale authorization role")
	}
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.otherToken, map[string]any{"is_active": false}, 200)
	f.request(t, "GET", "/auth/me", f.token, nil, 401)
	if n, _ := client.Exists(ctx, key).Result(); n != 0 {
		t.Fatal("inactive user cache persisted")
	}
	f.request(t, "PATCH", "/users/"+f.owner.ID.String(), f.otherToken, map[string]any{"is_active": true}, 200)
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
	f.request(t, "DELETE", "/users/"+f.owner.ID.String(), f.otherToken, nil, 204)
	if n, _ := client.Exists(ctx, key).Result(); n != 0 {
		t.Fatal("delete did not invalidate profile")
	}
	f.request(t, "GET", "/auth/me", f.token, nil, 401)
}

func TestAuthMeConcurrentEmailEdits(t *testing.T) {
	f, client, email, _ := newAuthCacheFixture(t)
	ctx := context.Background()
	f.request(t, "GET", "/auth/me", f.token, nil, 200)
	a, b := "a-"+email, "b-"+email
	for _, address := range []string{a, b} {
		if err := client.Set(ctx, repositories.AuthMeKey(address), "old destination cache", time.Hour).Err(); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { client.Del(context.Background(), repositories.AuthMeKey(a), repositories.AuthMeKey(b)) })
	service := services.NewUserService(repositories.NewCachedUserRepository(f.client, repositories.NewAuthMeCache(client)))
	gate := make(chan struct{})
	errs := make(chan error, 2)
	for _, address := range []string{a, b} {
		go func(address string) {
			<-gate
			_, err := service.Update(ctx, f.owner.ID, &dto.UserInput{Email: dto.Present(address)}, f.owner)
			errs <- err
		}(address)
	}
	close(gate)
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if n, _ := client.Exists(ctx, repositories.AuthMeKey(email), repositories.AuthMeKey(a), repositories.AuthMeKey(b)).Result(); n != 0 {
		t.Fatal("concurrent email edits left an intermediate cache key")
	}
	current, err := f.client.User.Get(ctx, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := profile(t, f.request(t, "GET", "/auth/me", f.token, nil, 200))["email"]; got != current.Email {
		t.Fatal("concurrent email update returned stale profile")
	}
}
