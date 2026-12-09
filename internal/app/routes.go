package app

import "github.com/gofiber/fiber/v3"

func (a *App) RegisterRoutes() {
	a.Server.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	api := a.Server.Group("/api")
	a.auth.RegisterPublicRoutes(api)
	protected := api.Group("", a.auth.Middleware())

	for _, module := range a.modules {
		module.RegisterRoutes(protected, a.auth.Guard)
	}
}
