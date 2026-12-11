package web

import (
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func TestHandleErrorStatusMapping(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		want     int
		mustHide string
	}{
		{"wrapped unique violation", domain.ErrInternal(fmt.Errorf("insert: %w", gorm.ErrDuplicatedKey)), 409, ""},
		{"raw fk violation", gorm.ErrForeignKeyViolated, 409, ""},
		{"plain internal", domain.ErrInternal(errors.New("dial tcp 10.0.0.5:5432")), 500, "10.0.0.5"},
		{"recovered panic text", fiber.NewError(500, "runtime error: integer divide by zero"), 500, "divide by zero"},
		{"client fiber error kept", fiber.NewError(400, "bad body"), 400, ""},
	}
	for _, tc := range cases {
		app := fiber.New()
		app.Get("/", func(c *fiber.Ctx) error { return HandleError(c, tc.err) })
		res, err := app.Test(httptest.NewRequest("GET", "/", nil))
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, res.StatusCode, tc.want)
		}
		if tc.mustHide != "" && strings.Contains(string(body), tc.mustHide) {
			t.Errorf("%s: leaked %q in %s", tc.name, tc.mustHide, body)
		}
	}
}
