package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

func RequestMiddleware(log *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		now := time.Now()
		err := c.Next()
		latency := time.Since(now)

		log.Info("request",
			"method", c.Method(),
			"path", c.Path(),
			"status", c.Response().StatusCode(),
			"latency", latency.String(),
		)
		return err
	}
}
