package middleware

import (
	"github.com/Rizz404/inventory-api/internal/utils"
	"github.com/gofiber/fiber/v2"
)

func OptionalAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// * Ambil token dari Authorization header
		tokenString, ok := bearerToken(c)
		if !ok {
			return c.Next()
		}

		// * Parse JWT token; invalid, refresh or deactivated-user tokens are treated as anonymous
		claims, err := utils.ValidateAccessToken(tokenString)
		if err != nil {
			return c.Next()
		}
		if valid, _ := refreshFromDB(c, claims); !valid {
			return c.Next()
		}

		// * Set user info jika token valid
		setUserLocals(c, claims)

		return c.Next()
	}
}
