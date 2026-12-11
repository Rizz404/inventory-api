package postgresql

// safeLangCode limits langCode to the supported set before it is inlined into ORDER BY subqueries.
// Bound vars would be safer, but GORM drops an OrderBy expression once another Order() is merged after it.
func safeLangCode(langCode string) string {
	switch langCode {
	case "en-US", "id-ID", "ja-JP":
		return langCode
	}
	return "en-US"
}
