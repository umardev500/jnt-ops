package app

import "github.com/gofiber/fiber/v3"

func (a *App) RegisterRoutes() {
	a.Server.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	api := a.Server.Group("/api")

	for _, module := range a.modules {
		module.RegisterRoutes(api)
	}
}
