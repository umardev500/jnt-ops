package app

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/umardev500/jnt-ops/internal/module/audit"
	"github.com/umardev500/jnt-ops/internal/platform/upload"
)

func (a *App) RegisterRoutes() {
	a.Server.Use(upload.PublicURLPrefix, static.New(upload.DefaultDir))
	a.Server.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	api := a.Server.Group("/api")
	a.auth.RegisterPublicRoutes(api)
	protected := api.Group("", a.auth.Middleware())
	protected.Use(audit.Middleware(a.audit))
	a.auth.RegisterProtectedRoutes(protected, a.auth.Guard)

	for _, module := range a.modules {
		module.RegisterRoutes(protected, a.auth.Guard)
	}
}
