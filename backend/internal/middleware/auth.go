package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/docreader/backend/internal/config"
	"github.com/docreader/backend/pkg/responses"
)

type ContextKey string

const (
	ContextUserID         ContextKey = "user_id"
	ContextOrganizationID ContextKey = "organization_id"
	ContextUserRole       ContextKey = "user_role"
	ContextUserEmail      ContextKey = "user_email"
)

func JWTProtected(cfg *config.JWTConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return responses.Unauthorized(c, "Missing authorization header")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return responses.Unauthorized(c, "Invalid authorization header format")
		}

		tokenString := parts[1]
		if tokenString == "" {
			return responses.Unauthorized(c, "Empty token")
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return []byte(cfg.Secret), nil
		})

		if err != nil || !token.Valid {
			return responses.Unauthorized(c, "Invalid or expired token")
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return responses.Unauthorized(c, "Invalid token claims")
		}

		userIDStr, ok := claims["sub"].(string)
		if !ok || userIDStr == "" {
			return responses.Unauthorized(c, "Invalid user ID in token")
		}

		orgIDStr, ok := claims["org"].(string)
		if !ok || orgIDStr == "" {
			return responses.Unauthorized(c, "Invalid organization ID in token")
		}

		role, _ := claims["role"].(string)
		email, _ := claims["email"].(string)

		if _, err := uuid.Parse(userIDStr); err != nil {
			return responses.Unauthorized(c, "Invalid user ID format")
		}

		if _, err := uuid.Parse(orgIDStr); err != nil {
			return responses.Unauthorized(c, "Invalid organization ID format")
		}

		c.Locals(string(ContextUserID), userIDStr)
		c.Locals(string(ContextOrganizationID), orgIDStr)
		c.Locals(string(ContextUserRole), role)
		c.Locals(string(ContextUserEmail), email)

		return c.Next()
	}
}

func GetUserID(c *fiber.Ctx) string {
	if id, ok := c.Locals(string(ContextUserID)).(string); ok {
		return id
	}
	return ""
}

func GetOrganizationID(c *fiber.Ctx) string {
	if id, ok := c.Locals(string(ContextOrganizationID)).(string); ok {
		return id
	}
	return ""
}

func GetUserRole(c *fiber.Ctx) string {
	if role, ok := c.Locals(string(ContextUserRole)).(string); ok {
		return role
	}
	return ""
}

func GetUserEmail(c *fiber.Ctx) string {
	if email, ok := c.Locals(string(ContextUserEmail)).(string); ok {
		return email
	}
	return ""
}
