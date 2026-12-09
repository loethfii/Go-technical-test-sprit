package main

import (
	"log"
	"os"

	"user-management-go/database"
	"user-management-go/handlers"
	"user-management-go/routes"
	"user-management-go/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan; menggunakan environment sistem")
	}

	config, err := services.LoadAuthConfig()
	if err != nil {
		log.Fatal(err)
	}

	database.InitDB()
	defer database.Close()
	database.InitRedis()
	defer database.RedisClient.Close()
	authCache := database.NewAuthCacheClient()
	defer authCache.Close()

	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler, BodyLimit: 1024 * 1024})
	app.Use(recover.New())
	app.Use(cors.New())
	routes.SetupRoutes(app, database.Client, config, authCache)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}
	if err := app.Listen(":" + port); err != nil {
		log.Printf("Server berhenti: %v", err)
	}
}
