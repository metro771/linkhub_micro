package delivery

import (
	"github.com/gofiber/fiber/v2"
	"github.com/metro771/linkhub/internal/delivery/middleware"
	"github.com/metro771/linkhub/internal/usecase/link"
)

type Router struct {
	app     *fiber.App
	service link.Service
	client  GrpcHandler
}

func NewRouter(app *fiber.App, service link.Service, client GrpcHandler) *Router {
	return &Router{
		app:     app,
		service: service,
		client:  client,
	}
}

func (r *Router) Register() {
	api := r.app.Group("/api/v1")
	api.Get("/:code", r.Redirect)
	api.Post("/register", r.RegisterUser)
	api.Post("/login", r.Login)

	registered := api.Group("/reg")
	registered.Use(middleware.RequireAuth(r.client))
	registered.Post("/links", r.CreateLink)
}
