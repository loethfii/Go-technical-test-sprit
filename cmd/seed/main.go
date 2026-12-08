package main

import (
	"context"
	"log"
	"os"
	"time"
	"user-management-go/database"
	"user-management-go/seeds"
)

func main() {
	// Deliberately do not load .env: Compose supplies an explicit local database.
	if os.Getenv("SEED_LOCAL_DATA") != "true" {
		log.Fatal("Local demo seeding requires SEED_LOCAL_DATA=true; use make setup for the local Docker database")
	}
	database.InitDB()
	defer database.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := seeds.Local(ctx, database.Client, time.Now()); err != nil {
		log.Fatal("Local demo seed failed; transaction rolled back. Check for conflicting demo emails, room codes, or booking slots")
	}
	log.Println("Local demo seed completed; existing fixture rows were preserved")
}
