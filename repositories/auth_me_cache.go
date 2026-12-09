package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// AuthMeCache stores response JSON only, never JWTs or password hashes.
// The owning process supplies a dedicated DB 0 client and closes it on shutdown.
type AuthMeCache struct{ client *redis.Client }

func NewAuthMeCache(client *redis.Client) *AuthMeCache {
	if client == nil || client.Options().DB != 0 {
		return nil
	}
	return &AuthMeCache{client: client}
}
func AuthMeKey(email string) string { return "auth:" + strings.ToLower(strings.TrimSpace(email)) }

// Absolute expiry avoids extending a JWT deadline by network/processing latency.
// Reading a shared email key can shorten, but never extend, its current TTL.
var getAuthMe = redis.NewScript(`
local value = redis.call('GET', KEYS[1])
if not value then return nil end
local clock = redis.call('TIME')
local now = tonumber(clock[1])*1000 + math.floor(tonumber(clock[2])/1000)
local expires = tonumber(ARGV[1])
if expires <= now then redis.call('DEL', KEYS[1]); return nil end
local ttl = redis.call('PTTL', KEYS[1])
if ttl < 0 or now + ttl > expires then redis.call('PEXPIREAT', KEYS[1], expires) end
return value
`)
var setAuthMe = redis.NewScript(`
local clock = redis.call('TIME')
local now = tonumber(clock[1])*1000 + math.floor(tonumber(clock[2])/1000)
local expires = tonumber(ARGV[2])
if expires <= now then return 0 end
local ttl = redis.call('PTTL', KEYS[1])
if ttl > 0 and now + ttl < expires then expires = now + ttl end
redis.call('SET', KEYS[1], ARGV[1])
redis.call('PEXPIREAT', KEYS[1], expires)
return 1
`)

func (c *AuthMeCache) Get(ctx context.Context, email string, expires time.Time) ([]byte, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	value, err := getAuthMe.Run(ctx, c.client, []string{AuthMeKey(email)}, expires.UnixMilli()).Text()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	return []byte(value), err == nil, err
}
func (c *AuthMeCache) Set(ctx context.Context, email string, value []byte, expires time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	return setAuthMe.Run(ctx, c.client, []string{AuthMeKey(email)}, value, expires.UnixMilli()).Err()
}
func (c *AuthMeCache) Invalidate(ctx context.Context, emails ...string) error {
	// Database commit must not lose invalidation just because the HTTP context ended.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
	defer cancel()
	keys := make([]string, 0, len(emails))
	for _, email := range emails {
		keys = append(keys, AuthMeKey(email))
	}
	if len(keys) == 0 {
		return nil
	}
	return c.client.Del(ctx, keys...).Err()
}
