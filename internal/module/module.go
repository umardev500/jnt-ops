package module

import "github.com/gofiber/fiber/v3"

type Module interface {
	RegisterRoutes(router fiber.Router)
}
