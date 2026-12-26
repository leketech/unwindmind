package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"

	"github.com/leketech/mental-health-app/config"
	"github.com/leketech/mental-health-app/middleware"
	"github.com/leketech/mental-health-app/routes"
	"github.com/leketech/mental-health-app/utils"
)

func main() {
	// A .env file is optional. Variables that are already set take precedence.
	if err := godotenv.Load(); err == nil {
		log.Println("Loaded .env file")
	}

	if err := utils.InitJWTSecret(); err != nil {
		log.Fatal(err)
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Failed to start: %v", err)
	}
	defer db.Close()
	log.Println("Database connected")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := newApp(db).Listen("0.0.0.0:" + port); err != nil {
		log.Fatalf("Failed to listen on port %s: %v", port, err)
	}
}

// newApp builds the API with all of its routes.
func newApp(db *sql.DB) *fiber.App {
	app := fiber.New(fiber.Config{
		CaseSensitive: true,
		StrictRouting: true,
		AppName:       "UnwindMind API",
	})

	app.Use(recover.New())
	app.Use(compress.New())
	app.Use(logger.New())

	// Only needed when the frontend is served from another origin, such as
	// the React development server.
	if origin := os.Getenv("CORS_ORIGIN"); origin != "" {
		app.Use(cors.New(cors.Config{
			AllowOrigins: origin,
			AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
			AllowHeaders: "Origin,Content-Type,Accept,Authorization",
		}))
	}

	app.Get("/health", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			log.Printf("Health check failed: %v", err)
			return c.Status(503).JSON(fiber.Map{"status": "unhealthy", "database": "disconnected"})
		}
		return c.JSON(fiber.Map{"status": "healthy", "database": "connected"})
	})

	// Public routes
	app.Post("/api/login", routes.Login(db))
	app.Post("/api/register", routes.Register(db))
	app.Post("/api/refresh", routes.RefreshToken(db))

	// Everything below needs a valid access token
	api := app.Group("/api", middleware.RequireAccessToken(db))

	api.Post("/logout", routes.Logout(db))
	api.Post("/chat", routes.ChatHandler)

	api.Get("/moods", routes.GetMoods(db))
	api.Post("/moods", routes.CreateMood(db))

	api.Get("/journals", routes.GetJournals(db))
	api.Post("/journals", routes.CreateJournal(db))
	api.Put("/journals/:id", routes.UpdateJournal(db))
	api.Delete("/journals/:id", routes.DeleteJournal(db))

	api.Get("/user/profile", routes.GetUserProfile(db))
	api.Put("/user/profile", routes.UpdateUserProfile(db))
	api.Get("/user/stats", routes.GetUserStats(db))
	api.Get("/user/export", routes.ExportUserData(db))

	return app
}
