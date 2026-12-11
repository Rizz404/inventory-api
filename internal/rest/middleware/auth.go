package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/utils"
	"github.com/Rizz404/inventory-api/internal/web"
	"github.com/gofiber/fiber/v2"
)

// * UserStatusChecker lets the middleware reject tokens of users that were deactivated or demoted after the token was issued
type UserStatusChecker interface {
	GetUserById(ctx context.Context, userId string) (domain.User, error)
}

var userStatusChecker UserStatusChecker

// * SetUserStatusChecker wires the live user lookup; without it only the token claims are trusted
func SetUserStatusChecker(c UserStatusChecker) {
	userStatusChecker = c
}

func bearerToken(c *fiber.Ctx) (string, bool) {
	auth := c.Get("Authorization")
	if len(auth) < 7 || !strings.EqualFold(auth[:7], "Bearer ") {
		return "", false
	}
	token := strings.TrimSpace(auth[7:])
	return token, token != ""
}

func setUserLocals(c *fiber.Ctx, claims *utils.JWTClaims) {
	c.Locals("id_user", claims.IDUser)
	if claims.Name != nil {
		c.Locals("name", *claims.Name)
	}
	if claims.Email != nil {
		c.Locals("email", *claims.Email)
	}
	if claims.Role != nil {
		c.Locals("role", domain.UserRole(*claims.Role))
	}
	if claims.IsActive != nil {
		c.Locals("is_active", *claims.IsActive)
	}
}

// * refreshFromDB overrides role/active claims with the current database state.
// * Returns (false, nil) when the user is gone or inactive; a non-nil error means the lookup itself failed.
func refreshFromDB(c *fiber.Ctx, claims *utils.JWTClaims) (bool, error) {
	if userStatusChecker == nil {
		return true, nil
	}
	user, err := userStatusChecker.GetUserById(c.UserContext(), claims.IDUser)
	if err != nil {
		var appErr *domain.AppError
		if errors.As(err, &appErr) && appErr.Code == fiber.StatusNotFound {
			return false, nil
		}
		return false, err
	}
	if !user.IsActive {
		return false, nil
	}
	role := string(user.Role)
	active := user.IsActive
	claims.Role = &role
	claims.IsActive = &active
	return true, nil
}

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tokenString, ok := bearerToken(c)
		if !ok {
			return web.HandleError(c, domain.ErrUnauthorizedWithKey(utils.ErrTokenInvalidKey))
		}

		claims, err := utils.ValidateAccessToken(tokenString)
		if err != nil {
			return web.HandleError(c, domain.ErrUnauthorizedWithKey(utils.ErrTokenInvalidKey))
		}
		// * A DB outage must surface as 5xx, not "Invalid token" (mobile clients log out on that message)
		valid, err := refreshFromDB(c, claims)
		if err != nil {
			return web.HandleError(c, err)
		}
		if !valid {
			return web.HandleError(c, domain.ErrUnauthorizedWithKey(utils.ErrTokenInvalidKey))
		}

		setUserLocals(c, claims)
		return c.Next()
	}
}
