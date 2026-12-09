package database

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func redisOptionsFromEnvironment() *redis.Options {
	host := os.Getenv("REDIS_HOST")
	port := os.Getenv("REDIS_PORT")
	password := os.Getenv("REDIS_PASSWORD")
	username := os.Getenv("REDIS_USERNAME")
	dbStr := os.Getenv("REDIS_DB")
	tlsEnabled := os.Getenv("REDIS_TLS") == "true"

	db, err := strconv.Atoi(dbStr)
	if err != nil {
		db = 0
	}

	opts := &redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		Username: username,
		DB:       db,
	}

	if tlsEnabled {
		opts.TLSConfig = &tls.Config{
			InsecureSkipVerify: false,
			ServerName:         host,
		}
	}

	return opts
}

func InitRedis() {
	RedisClient = redis.NewClient(redisOptionsFromEnvironment())

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := RedisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Peringatan: Gagal terhubung ke Redis: %v", err)
	} else {
		log.Println("Berhasil terhubung ke Redis!")
	}
}

// Auth profile caching always uses DB 0, independently of the general Redis DB.
func NewAuthCacheClient() *redis.Client {
	opts := redisOptionsFromEnvironment()
	opts.DB = 0
	opts.MaxRetries = -1
	opts.ContextTimeoutEnabled = true
	opts.DialTimeout = 500 * time.Millisecond
	opts.ReadTimeout = 500 * time.Millisecond
	opts.WriteTimeout = 500 * time.Millisecond
	return redis.NewClient(opts)
}
