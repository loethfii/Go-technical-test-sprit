package main

import (
	"crypto/tls"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func envMap(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestPostgresConfig(t *testing.T) {
	for _, mode := range []string{"disable", "require", "verify-full", ""} {
		t.Run(mode, func(t *testing.T) {
			password := "space 'quote' @:/?# sslmode=disable"
			config, err := postgresConfig(envMap(map[string]string{
				"DB_HOST": "db.example.invalid", "DB_PORT": "6543", "DB_NAME": "booking",
				"DB_USER": "reader@cloud", "DB_PASSWORD": password, "DB_SSLMODE": mode,
			}))
			if err != nil {
				t.Fatal(err)
			}
			if config.Host != "db.example.invalid" || config.Port != 6543 || config.Database != "booking" || config.User != "reader@cloud" || config.Password != password {
				t.Fatal("connection fields were not preserved")
			}
			if config.DefaultQueryExecMode != pgx.QueryExecModeCacheDescribe {
				t.Fatal("unexpected query execution mode")
			}
			if (config.TLSConfig == nil) != (mode == "disable") {
				t.Fatal("TLS does not match sslmode")
			}
			if mode == "verify-full" && (config.TLSConfig.InsecureSkipVerify || config.TLSConfig.ServerName != "db.example.invalid") {
				t.Fatal("verify-full must verify the cloud hostname")
			}
		})
	}
}

func TestPostgresConfigRejectsInvalidSettings(t *testing.T) {
	for _, override := range []map[string]string{
		{"DB_HOST": ""}, {"DB_USER": ""}, {"DB_NAME": ""},
		{"DB_PORT": "invalid"}, {"DB_SSLMODE": "invalid"},
	} {
		values := map[string]string{"DB_HOST": "localhost", "DB_USER": "reader", "DB_NAME": "booking", "DB_PASSWORD": "private-test-value"}
		for k, v := range override {
			values[k] = v
		}
		_, err := postgresConfig(envMap(values))
		if err == nil || strings.Contains(err.Error(), values["DB_PASSWORD"]) {
			t.Fatal("expected a configuration error without credentials")
		}
	}
}

func TestRedisOptions(t *testing.T) {
	opts, err := redisOptions(envMap(map[string]string{
		"REDIS_HOST": "cache.example.invalid", "REDIS_PORT": "6380",
		"REDIS_USERNAME": "reader", "REDIS_PASSWORD": "test @ password",
		"REDIS_DB": "3", "REDIS_TLS": "true",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if opts.Addr != "cache.example.invalid:6380" || opts.Username != "reader" || opts.Password != "test @ password" || opts.DB != 3 {
		t.Fatal("Redis settings were not preserved")
	}
	if opts.TLSConfig == nil || opts.TLSConfig.InsecureSkipVerify || opts.TLSConfig.ServerName != "cache.example.invalid" || opts.TLSConfig.MinVersion != tls.VersionTLS12 {
		t.Fatal("cloud TLS must verify certificates and hostname")
	}
	local, err := redisOptions(envMap(map[string]string{"REDIS_HOST": "::1"}))
	if err != nil || local.Addr != "[::1]:6379" || local.DB != 0 || local.TLSConfig != nil {
		t.Fatal("invalid default Redis configuration")
	}
}

func TestRedisOptionsRejectsInvalidSettings(t *testing.T) {
	for _, override := range []map[string]string{
		{"REDIS_HOST": ""}, {"REDIS_PORT": "bad"}, {"REDIS_PORT": "0"},
		{"REDIS_PORT": "65536"}, {"REDIS_DB": "bad"}, {"REDIS_DB": "-1"}, {"REDIS_TLS": "tru"},
	} {
		values := map[string]string{"REDIS_HOST": "localhost"}
		for k, v := range override {
			values[k] = v
		}
		if _, err := redisOptions(envMap(values)); err == nil {
			t.Fatal("expected invalid Redis configuration to fail")
		}
	}
}
