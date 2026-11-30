package middleware

import (
	"os"
	"strings"

	"sistem-absensi/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// GetJWTSecret returns the JWT signing secret from the environment.
func GetJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "supersecretkey_change_in_production"
	}
	return []byte(secret)
}

// JWTProtected validates the Bearer JWT token and injects user claims into Locals.
func JWTProtected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return utils.SendError(c, fiber.StatusUnauthorized, "Missing or invalid authorization header")
		}

		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return GetJWTSecret(), nil
		})

		if err != nil || !token.Valid {
			return utils.SendError(c, fiber.StatusUnauthorized, "Invalid or expired token")
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return utils.SendError(c, fiber.StatusUnauthorized, "Invalid token claims")
		}

		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			return utils.SendError(c, fiber.StatusUnauthorized, "Invalid user ID in token")
		}

		role, _ := claims["role"].(string)
		c.Locals("user_id", uint(userIDFloat))
		c.Locals("role", role)

		return c.Next()
	}
}

// RequireRole restricts access to users whose role matches one of the allowed roles.
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole, _ := c.Locals("role").(string)
		for _, r := range roles {
			if userRole == r {
				return c.Next()
			}
		}
		return utils.SendError(c, fiber.StatusForbidden, "Access denied: insufficient permissions")
	}
}
