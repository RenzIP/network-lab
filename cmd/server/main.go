package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/gofiber/fiber/v2"

	"github.com/renzip/network-lab/internal/httpserver"
)

func main() {
	_ = godotenv.Load()

    app := fiber.New(fiber.Config{
        ServerHeader: "Network-Lab",
        AppName:      "Network Lab v0.1",
        BodyLimit:    100 * 1024 * 1024, // allow up to 100MB uploads for bandwidth test
    })

	httpserver.RegisterMiddleware(app)
	httpserver.RegisterRoutes(app)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("Server running at %s\n", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatal(err)
	}
}
