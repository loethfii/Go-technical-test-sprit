package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/redis/go-redis/v9"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/handlers"
	"user-management-go/middlewares"
	"user-management-go/repositories"
	"user-management-go/services"
)

func SetupRoutes(app *fiber.App, client *ent.Client, config services.AuthConfig, cacheClients ...*redis.Client) {
	refs := repositories.NewReferences(client)
	var cache *repositories.AuthMeCache
	if len(cacheClients) > 0 {
		cache = repositories.NewAuthMeCache(cacheClients[0])
	}
	authService := &services.AuthService{Repo: refs, Config: config, MeCache: cache}
	authHandler := &handlers.AuthHandler{Service: authService}
	api := app.Group("/api/v1")
	auth := api.Group("/auth")
	throttle := limiter.New(limiter.Config{Max: 10, Expiration: time.Minute, LimitReached: func(c *fiber.Ctx) error {
		return &dto.APIError{Status: 429, Code: "rate_limited", Message: "Too many authentication attempts; try again later"}
	}})
	auth.Post("/register", throttle, authHandler.Register)
	auth.Post("/login", throttle, authHandler.Login)
	auth.Get("/me", middlewares.Authenticate(authService), authHandler.Me)
	protected := api.Group("", middlewares.Authenticate(authService))
	store := &repositories.BookingWorkflowRepository{Client: client}
	bookings := services.NewBookingWorkflow(store)
	series := services.NewSeriesWorkflow(store)
	handlers.RegisterBookingActions(protected, bookings, series)

	handlers.RegisterResource(protected, "/users", services.NewUserService(repositories.NewCachedUserRepository(client, cache)), func() *dto.UserInput { return &dto.UserInput{} })
	handlers.RegisterResource(protected, "/rooms", services.NewRoomService(repositories.NewRoomRepository(client)), func() *dto.RoomInput { return &dto.RoomInput{} })
	handlers.RegisterResource(protected, "/booking-series", series, func() *dto.BookingSeriesInput { return &dto.BookingSeriesInput{} })
	handlers.RegisterResource(protected, "/bookings", bookings, func() *dto.BookingInput { return &dto.BookingInput{} })
	handlers.RegisterResource(protected, "/booking-histories", services.NewBookingHistoryService(repositories.NewBookingHistoryRepository(client), refs), func() *dto.BookingHistoryInput { return &dto.BookingHistoryInput{} })
	handlers.RegisterResource(protected, "/notifications", services.NewNotificationService(repositories.NewNotificationRepository(client), refs), func() *dto.NotificationInput { return &dto.NotificationInput{} })
	app.Use(func(c *fiber.Ctx) error {
		return &dto.APIError{Status: 404, Code: "not_found", Message: "Endpoint not found"}
	})
}
