package main

import (
	"log"
	"main/common"
	"main/router"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	err := run()

	if err != nil {
		log.Fatalf("Failed to run application: %v", err)
	}
}

func run() error {
	// Initialize logger
	log := log.New(os.Stdout, "GoBack: ", log.LstdFlags)

	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Failed to load .env file")
	}

	// Init env
	err = common.LoadEnv()
	if err != nil {
		return err
	}

	// Create app
	app := fiber.New(fiber.Config{
		AppName:      "GoBack",
		ProxyHeader:  "GoBack",
		ServerHeader: "GoBack",
	})

	// Add middleware
	app.Use(cors.New())
	app.Use(func(c fiber.Ctx) error {
		log.Printf("Request: %s %s", c.Method(), c.Path())
		return c.Next()
	})

	// Add routes
	router.MainRouter(app)

	// Start server
	var port string
	if port = os.Getenv("PORT"); port == "" {
		port = "80"
	}

	log.Printf("Starting server on port %s", port)
	err = app.Listen(":" + port)
	if err != nil {
		return err
	}

	return nil
}
