package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/tnl/dip-chip-backend/handlers"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName: "DIP Chip Backend v1.0",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		// Only allow the local agent and the Vue dev server
		AllowOrigins: "http://localhost:3000,http://localhost:5173,http://127.0.0.1:3000",
		AllowMethods: "GET,POST,PUT,DELETE",
		AllowHeaders: "Content-Type,Authorization",
	}))

	// Health
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "UP"})
	})

	// API routes
	api := app.Group("/api/v1")
	api.Post("/identity/verify", handlers.VerifyIdentity)
	api.Post("/leads", handlers.CreateLead)
	api.Post("/loan/precheck", handlers.LoanPrecheck)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("[Backend] Starting on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("[Backend] Fatal: %v", err)
	}
}
