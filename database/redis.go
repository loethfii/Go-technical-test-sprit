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

func InitRedis() {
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

	RedisClient = redis.NewClient(opts)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := RedisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Peringatan: Gagal terhubung ke Redis: %v", err)
	} else {
		log.Println("Berhasil terhubung ke Redis!")
	}
}
