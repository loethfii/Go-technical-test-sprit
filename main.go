package main

import (
	"log"
	"os"

	"user-management-go/database"
	"user-management-go/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan; menggunakan environment sistem")
	}

	database.InitDB()
	defer database.Close()
	database.InitRedis()
	defer database.RedisClient.Close()

	app := fiber.New()
	app.Use(cors.New())
	routes.SetupRoutes(app)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}
	if err := app.Listen(":" + port); err != nil {
		log.Printf("Server berhenti: %v", err)
	}
}
