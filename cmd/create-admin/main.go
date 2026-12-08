package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"user-management-go/database"
	"user-management-go/dto"
	"user-management-go/repositories"
	"user-management-go/services"
)

func main() {
	_ = godotenv.Load()
	name := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	if name == "" {
		name = "Administrator"
	}
	email, err := dto.NormalizeEmail(os.Getenv("ADMIN_EMAIL"))
	if err != nil {
		log.Fatal("Set ADMIN_EMAIL to a valid email")
	}
	password := os.Getenv("ADMIN_PASSWORD")
	if err := dto.ValidatePassword(password); err != nil {
		log.Fatal("Set ADMIN_PASSWORD to a password containing 8 to 72 bytes")
	}
	if len([]rune(name)) > 150 {
		log.Fatal("ADMIN_NAME must not exceed 150 characters")
	}
	hash, err := services.HashPassword(password)
	if err != nil {
		log.Fatal("Could not hash password")
	}
	database.InitDB()
	defer database.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	account, err := repositories.NewReferences(database.Client).CreateAdmin(ctx, name, email, hash)
	if err != nil {
		log.Fatal("Could not create admin; the email may already be registered (existing accounts are never promoted automatically)")
	}
	fmt.Printf("Admin created: %s\n", account.ID)
}
