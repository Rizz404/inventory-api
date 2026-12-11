package middleware

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type fakeUsers map[string]domain.User

func (f fakeUsers) GetUserById(_ context.Context, id string) (domain.User, error) {
	u, ok := f[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound("user")
	}
	return u, nil
}

type failingUsers struct{}

func (failingUsers) GetUserById(context.Context, string) (domain.User, error) {
	return domain.User{}, domain.ErrInternal(errors.New("connection refused"))
}

func newTestApp() *fiber.App {
	app := fiber.New()
	app.Get("/me", AuthMiddleware(), func(c *fiber.Ctx) error {
		role, _ := c.Locals("role").(domain.UserRole)
		return c.SendString(string(role))
	})
	app.Get("/admin", AuthMiddleware(), AuthorizeRole(domain.RoleAdmin), func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})
	app.Get("/opt", OptionalAuth(), func(c *fiber.Ctx) error {
		id, _ := c.Locals("id_user").(string)
		return c.SendString("id=" + id)
	})
	return app
}

func do(t *testing.T, app *fiber.App, path, token string) (int, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestAuthMiddleware(t *testing.T) {
	t.Setenv("JWT_ACCESS_SECRET", "access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "refresh-secret")
	SetUserStatusChecker(fakeUsers{
		"admin":    {ID: "admin", Role: domain.RoleAdmin, IsActive: true},
		"demoted":  {ID: "demoted", Role: domain.RoleEmployee, IsActive: true},
		"inactive": {ID: "inactive", Role: domain.RoleAdmin, IsActive: false},
	})
	t.Cleanup(func() { SetUserStatusChecker(nil) })
	app := newTestApp()

	token := func(id, role string) string {
		s, err := utils.CreateAccessToken(&utils.CreateJWTPayload{IDUser: id, Role: role, IsActive: true})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	if code, _ := do(t, app, "/me", ""); code != fiber.StatusUnauthorized {
		t.Errorf("no token: got %d", code)
	}
	if code, body := do(t, app, "/admin", token("admin", "Admin")); code != 200 {
		t.Errorf("admin: got %d %s", code, body)
	}

	// * Demoted after token issue: DB role wins
	if code, _ := do(t, app, "/admin", token("demoted", "Admin")); code != fiber.StatusForbidden {
		t.Errorf("demoted admin token: got %d, want 403", code)
	}
	// * Deactivated or deleted user: token no longer works
	if code, _ := do(t, app, "/me", token("inactive", "Admin")); code != fiber.StatusUnauthorized {
		t.Errorf("inactive user: got %d, want 401", code)
	}
	if code, _ := do(t, app, "/me", token("ghost", "Admin")); code != fiber.StatusUnauthorized {
		t.Errorf("deleted user: got %d, want 401", code)
	}

	// * Refresh token must not authenticate API calls
	refresh, _ := utils.CreateRefreshToken("admin")
	if code, _ := do(t, app, "/me", refresh); code != fiber.StatusUnauthorized {
		t.Errorf("refresh token as bearer: got %d, want 401", code)
	}

	// * Empty-key forgery
	forged, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"id_user": "admin", "role": "Admin", "exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte(""))
	if code, _ := do(t, app, "/me", forged); code != fiber.StatusUnauthorized {
		t.Errorf("forged token: got %d, want 401", code)
	}

	// * Error message is what the mobile client matches on to force logout
	if _, body := do(t, app, "/me", "garbage"); !strings.Contains(body, "Invalid token") {
		t.Errorf("unexpected 401 body: %s", body)
	}

	// * DB failure during the user lookup must not look like an invalid token (would log every client out)
	SetUserStatusChecker(failingUsers{})
	if code, body := do(t, app, "/me", token("admin", "Admin")); code != fiber.StatusInternalServerError || strings.Contains(body, "Invalid token") {
		t.Errorf("db outage: got %d %s, want 500 without logout message", code, body)
	}
	SetUserStatusChecker(fakeUsers{"admin": {ID: "admin", Role: domain.RoleAdmin, IsActive: true}})

	// * OptionalAuth: invalid/refresh tokens are anonymous, valid ones identify the user
	if _, body := do(t, app, "/opt", refresh); body != "id=" {
		t.Errorf("optional auth with refresh token: %s", body)
	}
	if _, body := do(t, app, "/opt", token("admin", "Admin")); body != "id=admin" {
		t.Errorf("optional auth with valid token: %s", body)
	}
}
