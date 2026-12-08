package main

import (
	"crypto/tls"
	"errors"
	"net"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

func envDefault(getenv func(string) string, key, fallback string) string {
	if value := getenv(key); value != "" {
		return value
	}
	return fallback
}

func postgresConfig(getenv func(string) string) (*pgx.ConnConfig, error) {
	if getenv("DB_HOST") == "" || getenv("DB_USER") == "" || getenv("DB_NAME") == "" {
		return nil, errors.New("DB_HOST, DB_USER and DB_NAME are required")
	}
	// URL encoding keeps spaces, quotes and DSN-like text in credentials literal.
	dsn := &url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(getenv("DB_HOST"), envDefault(getenv, "DB_PORT", "5432")),
		User:   url.UserPassword(getenv("DB_USER"), getenv("DB_PASSWORD")),
		Path:   "/" + getenv("DB_NAME"),
	}
	params := url.Values{
		"sslmode":                 {envDefault(getenv, "DB_SSLMODE", "require")},
		"default_query_exec_mode": {"cache_describe"},
	}
	dsn.RawQuery = params.Encode()
	config, err := pgx.ParseConfig(dsn.String())
	if err != nil {
		// Driver errors may contain the DSN and credentials.
		return nil, errors.New("invalid PostgreSQL MCP configuration")
	}
	return config, nil
}

func redisOptions(getenv func(string) string) (*redis.Options, error) {
	host := getenv("REDIS_HOST")
	if host == "" {
		return nil, errors.New("REDIS_HOST is required")
	}
	port := envDefault(getenv, "REDIS_PORT", "6379")
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, errors.New("invalid REDIS_PORT")
	}
	db, err := strconv.Atoi(envDefault(getenv, "REDIS_DB", "0"))
	if err != nil || db < 0 {
		return nil, errors.New("invalid REDIS_DB")
	}
	tlsValue := envDefault(getenv, "REDIS_TLS", "false")
	if tlsValue != "true" && tlsValue != "false" {
		return nil, errors.New("REDIS_TLS must be true or false")
	}
	opts := &redis.Options{
		Addr:     net.JoinHostPort(host, port),
		Username: getenv("REDIS_USERNAME"), Password: getenv("REDIS_PASSWORD"), DB: db,
	}
	if tlsValue == "true" {
		opts.TLSConfig = &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	}
	return opts, nil
}
