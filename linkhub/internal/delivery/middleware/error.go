package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/metro771/linkhub/internal/domain"
)

func ErrorMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err == nil {
			return nil
		}

		switch {
		case errors.Is(err, domain.ErrLinkNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "link not found"})
		case errors.Is(err, domain.ErrInvalidLink):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid url"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
		}
	}
}
