package delivery

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

func (r *Router) CreateLink(c *fiber.Ctx) error {
	var body struct {
		URL string `json:"url"`
	}

	if err := c.BodyParser(&body); err != nil {
		slog.Error("body parsing error:", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid json",
		})
	}

	t := time.Now().Add(1 * time.Minute)
	link, err := r.service.Create(c.Context(), body.URL, &t)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"code": link.Code,
		"url":  link.URL,
	})

}

func (r *Router) Redirect(c *fiber.Ctx) error {
	code := c.Params("code")
	link, err := r.service.GetByCode(c.Context(), code)
	if err != nil {
		slog.Error("redirect error:", "error", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	slog.Info("Succesfull redirect to:", "code", code)
	return c.Redirect(link.URL, fiber.StatusFound)
}
