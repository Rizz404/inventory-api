package web

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

const MaxPageLimit = 100

// * QueryLimit parses ?limit, falling back to def for missing/invalid/non-positive values and capping at MaxPageLimit
func QueryLimit(c *fiber.Ctx, def int) int {
	limit, err := strconv.Atoi(c.Query("limit"))
	if err != nil || limit < 1 {
		return def
	}
	return min(limit, MaxPageLimit)
}

// * QueryOffset parses ?offset, treating missing/invalid/negative values as 0
func QueryOffset(c *fiber.Ctx) int {
	offset, err := strconv.Atoi(c.Query("offset"))
	if err != nil || offset < 0 {
		return 0
	}
	return offset
}
