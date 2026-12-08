package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"user-management-go/internal/localmcp"
)

func main() {
	var handler http.Handler
	switch os.Getenv("MCP_BACKEND") {
	case "postgres":
		dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable default_query_exec_mode=cache_describe", os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			log.Fatal("Cannot configure local PostgreSQL MCP")
		}
		defer db.Close()
		db.SetMaxOpenConns(5)
		handler = localmcp.Handler(localmcp.PostgresServer(db), db.PingContext)
	case "redis":
		client := redis.NewClient(&redis.Options{Addr: "redis:6379", DB: 0})
		defer client.Close()
		handler = localmcp.Handler(localmcp.RedisServer(client), func(ctx context.Context) error { return client.Ping(ctx).Err() })
	default:
		log.Fatal("MCP_BACKEND must be postgres or redis")
	}
	server := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Local %s MCP listening on :8080/mcp", os.Getenv("MCP_BACKEND"))
	log.Fatal(server.ListenAndServe())
}
