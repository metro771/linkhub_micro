package delivery

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type GrpcHandler interface {
	Register(ctx context.Context, email, password string) error
	Login(ctx context.Context, email, password string) (string, error)
	Verify(ctx context.Context, token string) error
}

func (r *Router) RegisterUser(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		log.Error("body parser error:", err)
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}

	if err := r.client.Register(c.Context(), req.Email, req.Password); err != nil {
		log.Error("grpc register error:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"result": "succesful registration"})
}

func (r *Router) Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&req); err != nil {
		log.Error("body parser error:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing fields"})
	}

	token, err := r.client.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		log.Error("grpc login error:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "login failed"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"token": token})
}

func (r *Router) Verify(c *fiber.Ctx) error {
	var token struct {
		Token string `json:"token"`
	}
	if err := c.BodyParser(&token); err != nil {
		log.Error("verify request parsing error:%v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err})
	}

	if err := r.client.Verify(c.Context(), token.Token); err != nil {
		log.Error("token validation error:%v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err})
	}
	return c.Status(fiber.StatusFound).JSON(fiber.Map{"token": "is valid"})
}
