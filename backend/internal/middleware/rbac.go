package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/docreader/backend/pkg/responses"
)

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := GetUserRole(c)
		if userRole == "" {
			return responses.Unauthorized(c, "User role not found")
		}

		for _, role := range roles {
			if userRole == role {
				return c.Next()
			}
		}

		return responses.Forbidden(c, "Insufficient permissions. Required role: "+roles[0])
	}
}

func RequireAdmin() fiber.Handler {
	return RequireRole("admin")
}

func RequireAdminOrMember() fiber.Handler {
	return RequireRole("admin", "member")
}

func RequireOwnerOrAdmin(ownerIDGetter func(*fiber.Ctx) string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := GetUserRole(c)
		if userRole == "admin" {
			return c.Next()
		}

		ownerID := ownerIDGetter(c)
		if ownerID == "" || ownerID != GetUserID(c) {
			return responses.Forbidden(c, "You do not have permission to access this resource")
		}

		return c.Next()
	}
}
