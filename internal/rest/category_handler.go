package rest

import (
	"context"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/rest/middleware"
	"github.com/Rizz404/inventory-api/internal/web"
	"github.com/gofiber/fiber/v2"
)

// * CategoryService interface defines the contract for category business operations
type CategoryService interface {
	// * MUTATION
	CreateCategory(ctx context.Context, payload *domain.CreateCategoryPayload, imageFile *multipart.FileHeader) (domain.CategoryResponse, error)
	BulkCreateCategories(ctx context.Context, payload *domain.BulkCreateCategoriesPayload) (domain.BulkCreateCategoriesResponse, error)
	UpdateCategory(ctx context.Context, categoryId string, payload *domain.UpdateCategoryPayload, imageFile *multipart.FileHeader, langCode string) (domain.CategoryResponse, error)
	DeleteCategory(ctx context.Context, categoryId string) error
	BulkDeleteCategories(ctx context.Context, payload *domain.BulkDeleteCategoriesPayload) (domain.BulkDeleteCategoriesResponse, error)

	// * QUERY
	GetCategoriesPaginated(ctx context.Context, params domain.CategoryParams, langCode string) ([]domain.CategoryResponse, int64, error)
	GetCategoriesCursor(ctx context.Context, params domain.CategoryParams, langCode string) ([]domain.CategoryResponse, error)
	GetCategoryById(ctx context.Context, categoryId string, langCode string) (domain.CategoryResponse, error)
	GetCategoryByCode(ctx context.Context, categoryCode string, langCode string) (domain.CategoryResponse, error)
	CheckCategoryExists(ctx context.Context, categoryId string) (bool, error)
	CheckCategoryCodeExists(ctx context.Context, categoryCode string) (bool, error)
	CountCategories(ctx context.Context, params domain.CategoryParams) (int64, error)
	GetCategoryStatistics(ctx context.Context) (domain.CategoryStatisticsResponse, error)
}

type CategoryHandler struct {
	Service CategoryService
}

func NewCategoryHandler(app fiber.Router, s CategoryService) {
	handler := &CategoryHandler{
		Service: s,
	}

	// * Bisa di group
	// ! routenya bisa tabrakan hati-hati
	categories := app.Group("/categories")

	// * Create
	categories.Post("/",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin),
		handler.CreateCategory,
	)
	categories.Post("/bulk",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin),
		handler.BulkCreateCategories,
	)

	categories.Get("/", handler.GetCategoriesPaginated)
	categories.Get("/statistics", handler.GetCategoryStatistics)
	categories.Get("/cursor", handler.GetCategoriesCursor)
	categories.Get("/count", handler.CountCategories)
	categories.Get("/code/:code", handler.GetCategoryByCode)
	categories.Get("/check/code/:code", handler.CheckCategoryCodeExists)
	categories.Get("/check/:id", handler.CheckCategoryExists)
	categories.Get("/:id", handler.GetCategoryById)
	categories.Patch("/:id",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin),
		handler.UpdateCategory,
	)
	categories.Delete("/:id",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin),
		handler.DeleteCategory,
	)
	categories.Post("/bulk-delete",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin),
		handler.BulkDeleteCategories,
	)
}

func (h *CategoryHandler) parseCategoryFiltersAndSort(c *fiber.Ctx) (domain.CategoryParams, error) {
	params := domain.CategoryParams{}

	// * Parse search query
	search := c.Query("search")
	if search != "" {
		params.SearchQuery = &search
	}

	// * Parse sorting options
	sortBy := c.Query("sortBy")
	if sortBy != "" {
		sortOrder := c.Query("sortOrder", "desc")
		params.Sort = &domain.CategorySortOptions{
			Field: domain.CategorySortField(sortBy),
			Order: domain.SortOrder(sortOrder),
		}
	}

	// * Parse filtering options
	filters := &domain.CategoryFilterOptions{}

	if parentID := c.Query("parentId"); parentID != "" {
		filters.ParentID = &parentID
	}

	if hasParentStr := c.Query("hasParent"); hasParentStr != "" {
		hasParent, err := strconv.ParseBool(hasParentStr)
		if err == nil {
			filters.HasParent = &hasParent
		}
	}

	params.Filters = filters

	return params, nil
}

// *===========================MUTATION===========================*
func (h *CategoryHandler) BulkCreateCategories(c *fiber.Ctx) error {
	var payload domain.BulkCreateCategoriesPayload

	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	categories, err := h.Service.BulkCreateCategories(c.Context(), &payload)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusCreated, domain.SuccessCategoriesBulkCreatedKey, categories)
}

func (h *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	var payload domain.CreateCategoryPayload

	// Check content type to determine parsing method
	contentType := c.Get("Content-Type")
	var imageFile *multipart.FileHeader

	if strings.Contains(contentType, "multipart/form-data") {
		// Parse multipart form data with JSON unmarshaling support
		if err := web.ParseFormAndValidate(c, &payload); err != nil {
			return web.HandleError(c, err)
		}

		// Try to get image file (optional)
		file, err := c.FormFile("image")
		if err == nil {
			imageFile = file
		} else if err.Error() != "there is no uploaded file associated with the given key" {
			// Only return error if it's not "file not found" error
			return web.HandleError(c, domain.ErrBadRequest(err.Error()))
		}
		// Note: We don't return error if image file is missing since it's optional
	} else {
		// Parse JSON/form-urlencoded data
		if err := web.ParseAndValidate(c, &payload); err != nil {
			return web.HandleError(c, err)
		}
	}

	category, err := h.Service.CreateCategory(c.Context(), &payload, imageFile)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusCreated, domain.SuccessCategoryCreatedKey, category)
}

func (h *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrCategoryIDRequiredKey))
	}

	var payload domain.UpdateCategoryPayload

	// Check content type to determine parsing method
	contentType := c.Get("Content-Type")
	var imageFile *multipart.FileHeader

	if strings.Contains(contentType, "multipart/form-data") {
		// Parse multipart form data with JSON unmarshaling support
		if err := web.ParseFormAndValidate(c, &payload); err != nil {
			return web.HandleError(c, err)
		}

		// Try to get image file (optional)
		file, err := c.FormFile("image")
		if err == nil {
			imageFile = file
		} else if err.Error() != "there is no uploaded file associated with the given key" {
			// Only return error if it's not "file not found" error
			return web.HandleError(c, domain.ErrBadRequest(err.Error()))
		}
		// Note: We don't return error if image file is missing since it's optional
	} else {
		// Parse JSON/form-urlencoded data
		if err := web.ParseAndValidate(c, &payload); err != nil {
			return web.HandleError(c, err)
		}
	}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	category, err := h.Service.UpdateCategory(c.Context(), id, &payload, imageFile, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryUpdatedKey, category)
}

func (h *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrCategoryIDRequiredKey))
	}

	err := h.Service.DeleteCategory(c.Context(), id)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryDeletedKey, nil)
}

func (h *CategoryHandler) BulkDeleteCategories(c *fiber.Ctx) error {
	var payload domain.BulkDeleteCategoriesPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	result, err := h.Service.BulkDeleteCategories(c.Context(), &payload)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoriesBulkDeletedKey, result)
}

// *===========================QUERY===========================*
func (h *CategoryHandler) GetCategoriesPaginated(c *fiber.Ctx) error {
	params, err := h.parseCategoryFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	params.Pagination = &domain.PaginationOptions{Limit: limit, Offset: offset}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	categories, total, err := h.Service.GetCategoriesPaginated(c.Context(), params, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.SuccessWithOffsetInfo(c, fiber.StatusOK, domain.SuccessCategoryRetrievedKey, categories, int(total), limit, (offset/limit)+1)
}

func (h *CategoryHandler) GetCategoriesCursor(c *fiber.Ctx) error {
	params, err := h.parseCategoryFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	cursor := c.Query("cursor")
	params.Pagination = &domain.PaginationOptions{Limit: limit, Cursor: cursor}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	categories, err := h.Service.GetCategoriesCursor(c.Context(), params, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	var nextCursor string
	hasNextPage := len(categories) == limit
	if hasNextPage {
		nextCursor = categories[len(categories)-1].ID
	}

	return web.SuccessWithCursor(c, fiber.StatusOK, domain.SuccessCategoryRetrievedKey, categories, nextCursor, hasNextPage, limit)
}

func (h *CategoryHandler) GetCategoryById(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrCategoryIDRequiredKey))
	}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	category, err := h.Service.GetCategoryById(c.Context(), id, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryRetrievedKey, category)
}

func (h *CategoryHandler) GetCategoryByCode(c *fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrCategoryCodeRequiredKey))
	}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	category, err := h.Service.GetCategoryByCode(c.Context(), code, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryRetrievedByCodeKey, category)
}

func (h *CategoryHandler) CheckCategoryExists(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrCategoryIDRequiredKey))
	}

	exists, err := h.Service.CheckCategoryExists(c.Context(), id)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryExistenceCheckedKey, map[string]bool{"exists": exists})
}

func (h *CategoryHandler) CheckCategoryCodeExists(c *fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrCategoryCodeRequiredKey))
	}

	exists, err := h.Service.CheckCategoryCodeExists(c.Context(), code)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryCodeExistenceCheckedKey, map[string]bool{"exists": exists})
}

func (h *CategoryHandler) CountCategories(c *fiber.Ctx) error {
	params, err := h.parseCategoryFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	count, err := h.Service.CountCategories(c.Context(), params)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryCountedKey, count)
}

func (h *CategoryHandler) GetCategoryStatistics(c *fiber.Ctx) error {
	stats, err := h.Service.GetCategoryStatistics(c.Context())
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessCategoryStatisticsRetrievedKey, stats)
}
