package web

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestGetLanguageFromContext(t *testing.T) {
	cases := []struct {
		accept, xLang, want string
	}{
		{"", "", "en-US"},
		{"ja-JP,en;q=0.9", "", "ja-JP"},
		{"id", "", "id-ID"},
		{"EN-gb", "", "en-US"},
		{"fr-FR", "", "en-US"},
		{"x' OR '1'='1", "", "en-US"},
		{"", "ja", "ja-JP"},
		{"", "'; DROP TABLE users; --", "en-US"},
	}

	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString(GetLanguageFromContext(c)) })

	for _, tc := range cases {
		req := httptest.NewRequest("GET", "/", nil)
		if tc.accept != "" {
			req.Header.Set("Accept-Language", tc.accept)
		}
		if tc.xLang != "" {
			req.Header.Set("X-Language", tc.xLang)
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 16)
		n, _ := res.Body.Read(buf)
		if got := string(buf[:n]); got != tc.want {
			t.Errorf("Accept-Language=%q X-Language=%q: got %q, want %q", tc.accept, tc.xLang, got, tc.want)
		}
	}
}
