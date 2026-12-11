package middleware

import (
	"crypto/subtle"
	"os"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/utils"
	"github.com/Rizz404/inventory-api/internal/web"
	"github.com/gofiber/fiber/v2"
)

const (
	APIKeyHeader = "X-API-Key" // #nosec G101 -- header name, not a credential
)

// APIKeyMiddleware validates API key for mobile client access
func APIKeyMiddleware() fiber.Handler {
	environment := os.Getenv("ENVIRONMENT")
	// Skip API key validation in development mode
	if environment == "development" {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		panic("API_KEY environment variable not set")
	}

	return func(c *fiber.Ctx) error {
		clientKey := c.Get(APIKeyHeader)

		if clientKey == "" {
			return web.HandleError(c, domain.ErrUnauthorizedWithKey(utils.ErrAPIKeyMissingKey))
		}

		if subtle.ConstantTimeCompare([]byte(clientKey), []byte(apiKey)) != 1 {
			return web.HandleError(c, domain.ErrUnauthorizedWithKey(utils.ErrAPIKeyInvalidKey))
		}

		return c.Next()
	}
}
