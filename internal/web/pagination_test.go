package web

import (
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestQueryLimitAndOffset(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString(fmt.Sprintf("%d/%d", QueryLimit(c, 10), QueryOffset(c)))
	})

	cases := map[string]string{
		"":                        "10/0",
		"?limit=0":                "10/0",
		"?limit=-1&offset=-3":     "10/0",
		"?limit=abc&offset=x":     "10/0",
		"?limit=25&offset=50":     "25/50",
		"?limit=100000":           "100/0",
		"?limit=100&offset=99999": "100/99999",
	}
	for q, want := range cases {
		res, err := app.Test(httptest.NewRequest("GET", "/"+q, nil))
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		if got := string(body); got != want {
			t.Errorf("%q: got %s, want %s", q, got, want)
		}
	}
}

func TestValidationErrorNeverEchoesPassword(t *testing.T) {
	type payload struct {
		Email    string `validate:"required,email"`
		Password string `validate:"required,min=8"`
	}
	err := Validate(&payload{Email: "not-an-email", Password: "short"})
	ve, ok := err.(ValidationErrors)
	if !ok || len(ve) != 2 {
		t.Fatalf("unexpected validation result: %v", err)
	}
	for _, e := range ve {
		if e.Field == "Password" && e.Value != "" {
			t.Errorf("password value echoed: %q", e.Value)
		}
		if e.Field == "Email" && e.Value != "not-an-email" {
			t.Errorf("non-secret value should still be echoed, got %q", e.Value)
		}
	}
}
