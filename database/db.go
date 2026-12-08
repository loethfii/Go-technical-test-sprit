package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	entsql "entgo.io/ent/dialect/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Client is the Ent SQL driver. Wrap it with ent.NewClient(ent.Driver(Client))
// after generating the first application schema.
var Client *entsql.Driver

func InitDB() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	sslmode := os.Getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "require"
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=%s default_query_exec_mode=cache_describe",
		host, port, user, dbname, password, sslmode)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi database Postgres: %v", err)
	}

	drv := entsql.OpenDB("postgres", db)
	client := drv

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		client.Close()
		log.Fatalf("Gagal terhubung ke Postgres: %v", err)
	}

	Client = client
}

func Close() {
	if Client != nil {
		Client.Close()
	}
}
