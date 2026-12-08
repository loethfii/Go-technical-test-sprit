package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"user-management-go/internal/localmcp"
)

func main() {
	// Existing process environment takes precedence over the optional host .env.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatal("Cannot load MCP environment file")
	}
	var handler http.Handler
	switch os.Getenv("MCP_BACKEND") {
	case "postgres":
		config, err := postgresConfig(os.Getenv)
		if err != nil {
			log.Fatal("Cannot configure PostgreSQL MCP; check DB_* settings")
		}
		db := stdlib.OpenDB(*config)
		defer db.Close()
		db.SetMaxOpenConns(5)
		handler = localmcp.Handler(localmcp.PostgresServer(db), db.PingContext)
	case "redis":
		opts, err := redisOptions(os.Getenv)
		if err != nil {
			log.Fatal("Cannot configure Redis MCP; check REDIS_* settings")
		}
		client := redis.NewClient(opts)
		defer client.Close()
		handler = localmcp.Handler(localmcp.RedisServer(client), func(ctx context.Context) error { return client.Ping(ctx).Err() })
	default:
		log.Fatal("MCP_BACKEND must be postgres or redis")
	}
	server := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("%s MCP listening on :8080/mcp", os.Getenv("MCP_BACKEND"))
	log.Fatal(server.ListenAndServe())
}
