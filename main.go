package main

import (
	"log"
	"os"

	"urlshortner/controllers"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Fatal("❌ Error loading .env file")
	}

	// Initialize MongoDB
	controllers.Init()

	// Create Fiber app
	app := fiber.New()

	// Routes
	app.Static("/", "./frontend")
	app.Use(cors.New(cors.Config{
    AllowOrigins: "*",
    AllowHeaders: "Origin, Content-Type, Accept",
}))
	app.Post("/shorten", controllers.ShortenURL)
	app.Get("/:shortID", controllers.RedirectURL)

	// Start server
	port := os.Getenv("PORT")
	log.Printf("🚀 Server running on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}
