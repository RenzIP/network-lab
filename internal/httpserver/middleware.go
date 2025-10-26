package httpserver

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

func RegisterMiddleware(app *fiber.App) {
	// Simple request logger
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		dur := time.Since(start)
		c.Set("X-Response-Time", dur.String())
		return err
	})

	// Basic CORS
	app.Use(func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	})
}
