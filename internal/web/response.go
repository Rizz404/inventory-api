package web

import (
	"errors"
	"log"
	"math"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/utils"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type OffsetInfo struct {
	Total       int  `json:"total"`
	PerPage     int  `json:"perPage"`
	CurrentPage int  `json:"currentPage"`
	TotalPages  int  `json:"totalPages"`
	HasPrevPage bool `json:"hasPrevPage"`
	HasNextPage bool `json:"hasNextPage"`
}

// * Buat yang cursor base pagination
type CursorInfo struct {
	NextCursor  string `json:"nextCursor"`
	HasNextPage bool   `json:"hasNextPage"`
	PerPage     int    `json:"perPage"`
	Total       int    `json:"total,omitempty"`
}

type SuccessResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type SuccessOffsetResponse struct {
	Status     string     `json:"status"`
	Message    string     `json:"message"`
	Data       any        `json:"data,omitempty"`
	Pagination OffsetInfo `json:"pagination"`
}

type SuccessCursorResponse struct {
	Status  string     `json:"status"`
	Message string     `json:"message"`
	Data    any        `json:"data,omitempty"`
	Cursor  CursorInfo `json:"cursor"`
}

type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Error   any    `json:"error,omitempty"`
}

// * Success creates a localized success response
func Success(c *fiber.Ctx, code int, messageKey utils.MessageKey, data any) error {
	// * Get language from context
	langCode := GetLanguageFromContext(c)
	message := utils.GetLocalizedMessage(messageKey, langCode)

	return c.Status(code).JSON(SuccessResponse{
		Status:  "success",
		Message: message,
		Data:    data,
	})
}

// * SuccessWithOffsetInfo creates a localized success response with pagination info
func SuccessWithOffsetInfo(c *fiber.Ctx, code int, messageKey utils.MessageKey, data any, total int, perPage int, currentPage int) error {
	// * Get language from context
	langCode := GetLanguageFromContext(c)
	message := utils.GetLocalizedMessage(messageKey, langCode)

	totalPages := 0
	if perPage > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(perPage)))
	}

	pageInfo := OffsetInfo{
		Total:       total,
		PerPage:     perPage,
		CurrentPage: currentPage,
		TotalPages:  totalPages,
		HasPrevPage: currentPage > 1,
		HasNextPage: currentPage < totalPages,
	}

	return c.Status(code).JSON(SuccessOffsetResponse{
		Status:     "success",
		Message:    message,
		Data:       data,
		Pagination: pageInfo,
	})
}

// * SuccessWithCursor creates a localized success response with cursor pagination info
func SuccessWithCursor(c *fiber.Ctx, code int, messageKey utils.MessageKey, data any, nextCursor string, hasNextPage bool, perPage int, total ...int) error {
	// * Get language from context
	langCode := GetLanguageFromContext(c)
	message := utils.GetLocalizedMessage(messageKey, langCode)

	cursorInfo := CursorInfo{
		NextCursor:  nextCursor,
		HasNextPage: hasNextPage,
		PerPage:     perPage,
	}

	if len(total) > 0 {
		cursorInfo.Total = total[0]
	}

	return c.Status(code).JSON(SuccessCursorResponse{
		Status:  "success",
		Message: message,
		Data:    data,
		Cursor:  cursorInfo,
	})
}

func Error(c *fiber.Ctx, code int, message string, errorDetails any) error {
	return c.Status(code).JSON(ErrorResponse{
		Status:  "error",
		Message: message,
		Error:   errorDetails,
	})
}

// * HandleError creates a localized error response
func HandleError(c *fiber.Ctx, err error) error {
	// * Get language from context
	langCode := GetLanguageFromContext(c)

	// * Handle validation errors first
	var validationErr *FiberValidationError
	if errors.As(err, &validationErr) {
		message := utils.GetLocalizedMessage(utils.ErrValidationKey, langCode)
		return Error(c, fiber.StatusBadRequest, message, validationErr.Errors)
	}

	// * Constraint violations are client errors, not server faults (requires gorm TranslateError)
	if errors.Is(err, gorm.ErrDuplicatedKey) || errors.Is(err, gorm.ErrForeignKeyViolated) {
		return Error(c, fiber.StatusConflict, utils.GetLocalizedMessage(utils.ErrConflictKey, langCode), nil)
	}

	// * Handle domain app errors
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		if appErr.Code >= 500 {
			// * Log error aslinya dari AppError
			log.Printf("error: internal server error handled: %v", appErr.Unwrap())
		}

		// * Use localized message if available
		message := appErr.GetLocalizedMessage(langCode)
		return Error(c, appErr.Code, message, nil)
	}

	// * Handle fiber errors; 5xx messages may carry runtime internals (e.g. recovered panics)
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		if fiberErr.Code >= 500 {
			log.Printf("error: fiber error: %v", fiberErr.Message)
			return Error(c, fiberErr.Code, utils.GetLocalizedMessage(utils.ErrInternalKey, langCode), nil)
		}
		return Error(c, fiberErr.Code, fiberErr.Message, nil)
	}

	// * Untuk error yang tidak terduga, ini adalah fallback
	log.Printf("error: unexpected internal error: %v", err)
	message := utils.GetLocalizedMessage(utils.ErrInternalKey, langCode)
	return Error(c, fiber.StatusInternalServerError, message, nil)
}
