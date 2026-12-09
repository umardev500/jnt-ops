package module

import "github.com/gofiber/fiber/v3"

type Guard func(featureName, permissionName string) fiber.Handler

type Module interface {
	RegisterRoutes(router fiber.Router, guard Guard)
}
