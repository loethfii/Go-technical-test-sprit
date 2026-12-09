package database

import "testing"

func TestAuthCacheAlwaysUsesDBZero(t *testing.T) {
	t.Setenv("REDIS_HOST", "cache.example.invalid")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_DB", "5")
	t.Setenv("REDIS_USERNAME", "demo-user")
	t.Setenv("REDIS_PASSWORD", "test-only")
	t.Setenv("REDIS_TLS", "true")
	general := redisOptionsFromEnvironment()
	cache := NewAuthCacheClient()
	defer cache.Close()
	opts := cache.Options()
	if general.DB != 5 || opts.DB != 0 || general.Addr != opts.Addr || general.Username != opts.Username || general.Password != opts.Password || opts.TLSConfig == nil || opts.TLSConfig.ServerName != "cache.example.invalid" || opts.TLSConfig.InsecureSkipVerify {
		t.Fatal("DB 0 isolation changed connection credentials/TLS")
	}
	if !opts.ContextTimeoutEnabled || opts.MaxRetries != 0 {
		t.Fatal("cache error path is not bounded")
	}
}
