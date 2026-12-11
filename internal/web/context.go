package web

import (
	"strings"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/gofiber/fiber/v2"
)

// * GetUserFromContext helper function untuk ambil user info dari context
func GetUserFromContext(c *fiber.Ctx) (idUser string, name string, email string, role domain.UserRole, isActive bool, ok bool) {
	idUser, ok1 := c.Locals("id_user").(string)
	name, ok2 := c.Locals("name").(string)
	email, ok3 := c.Locals("email").(string)
	role, ok4 := c.Locals("role").(domain.UserRole)
	isActive, ok5 := c.Locals("is_active").(bool)

	return idUser, name, email, role, isActive, ok1 && ok2 && ok3 && ok4 && ok5
}

// * GetUserIDFromContext helper function untuk ambil user ID saja
func GetUserIDFromContext(c *fiber.Ctx) (string, bool) {
	idUser, ok := c.Locals("id_user").(string)
	return idUser, ok
}

// * GetLanguageFromContext helper function untuk ambil bahasa dari header Accept-Language
// * Selalu mengembalikan kode yang didukung (en-US, id-ID, ja-JP); nilai header mentah tidak pernah diteruskan
// * karena beberapa repository menyisipkan langCode ke SQL.
func GetLanguageFromContext(c *fiber.Ctx) string {
	// * Check Accept-Language header
	acceptLang := c.Get("Accept-Language")
	if acceptLang != "" {
		// * Parse Accept-Language header (e.g., "en-US,en;q=0.9,id;q=0.8"); first language wins
		firstLang := strings.TrimSpace(strings.Split(acceptLang, ",")[0])
		if idx := strings.Index(firstLang, ";"); idx != -1 {
			firstLang = firstLang[:idx]
		}
		if lang, ok := normalizeLanguage(firstLang); ok {
			return lang
		}
	}

	// * Check X-Language header as fallback
	if lang, ok := normalizeLanguage(c.Get("X-Language")); ok {
		return lang
	}

	// * Default language
	return "en-US"
}

func normalizeLanguage(lang string) (string, bool) {
	lang = strings.ToLower(strings.TrimSpace(lang))
	switch {
	case strings.HasPrefix(lang, "en"):
		return "en-US", true
	case strings.HasPrefix(lang, "id"):
		return "id-ID", true
	case strings.HasPrefix(lang, "ja"):
		return "ja-JP", true
	}
	return "", false
}
