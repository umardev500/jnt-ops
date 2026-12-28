package audit

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog/log"
	"github.com/umardev500/jnt-ops/internal/module/auth"
)

// Middleware records authenticated state-changing requests without recording
// request bodies, which may contain passwords, tokens, or other secrets.
func Middleware(service *Service) fiber.Handler {
	return func(c fiber.Ctx) error {
		if !isWriteMethod(c.Method()) {
			return c.Next()
		}

		nextErr := c.Next()
		claims, authenticated := auth.ClaimsFromContext(c)
		if !authenticated {
			return nextErr
		}
		statusCode := c.Response().StatusCode()
		if nextErr != nil {
			var fiberErr *fiber.Error
			if errors.As(nextErr, &fiberErr) {
				statusCode = fiberErr.Code
			} else if statusCode < fiber.StatusBadRequest {
				statusCode = fiber.StatusInternalServerError
			}
		}

		event := eventFromRequest(c, claims.UserID, statusCode)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := service.Record(ctx, event); err != nil {
			log.Error().Err(err).Msg("failed to record audit event")
		}
		return nextErr
	}
}

func isWriteMethod(method string) bool {
	switch method {
	case fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete:
		return true
	default:
		return false
	}
}

func eventFromRequest(c fiber.Ctx, actorID, statusCode int) Event {
	path := c.Path()
	segments := strings.Split(strings.Trim(strings.TrimPrefix(path, "/api"), "/"), "/")
	resource := "api"
	resourceID := ""
	if len(segments) > 0 && segments[0] != "" {
		resource = segments[0]
	}
	resourceIndex := 0
	if resource == "rbac" && len(segments) > 1 {
		resource = "rbac." + segments[1]
		resourceIndex = 1
	}
	if len(segments) > resourceIndex+1 {
		candidate := segments[resourceIndex+1]
		if _, err := strconv.Atoi(candidate); err == nil {
			resourceID = candidate
		}
		if candidate == "me" && resource == "users" {
			resourceID = strconv.Itoa(actorID)
		}
	}

	action := map[string]string{
		fiber.MethodPost:   "create",
		fiber.MethodPut:    "update",
		fiber.MethodPatch:  "update",
		fiber.MethodDelete: "delete",
	}[c.Method()]
	if len(segments) > resourceIndex+2 {
		last := segments[len(segments)-1]
		switch last {
		case "hard":
			action = "hard_delete"
		case "checkout", "return":
			action = last
		case "permissions", "roles", "status":
			action = last + ".update"
		case "profile":
			action = "profile.update"
		case "avatar":
			action = "avatar.upload"
		}
	}

	event := Event{
		ActorID:    actorID,
		Action:     action,
		Resource:   resource,
		Method:     c.Method(),
		Path:       path,
		StatusCode: statusCode,
	}
	if resourceID != "" {
		event.ResourceID = &resourceID
	}
	if ip := c.IP(); ip != "" {
		event.IPAddress = &ip
	}
	if agent := c.Get(fiber.HeaderUserAgent); agent != "" {
		event.UserAgent = &agent
	}
	return event
}
