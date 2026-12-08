package rest

import (
	"context"
	"strconv"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/rest/middleware"
	"github.com/Rizz404/inventory-api/internal/web"
	"github.com/gofiber/fiber/v2"
)

// MaintenanceScheduleService business operations
type MaintenanceScheduleService interface {
	CreateMaintenanceSchedule(ctx context.Context, payload *domain.CreateMaintenanceSchedulePayload, createdBy string) (domain.MaintenanceScheduleResponse, error)
	UpdateMaintenanceSchedule(ctx context.Context, scheduleId string, payload *domain.UpdateMaintenanceSchedulePayload, langCode string) (domain.MaintenanceScheduleResponse, error)
	DeleteMaintenanceSchedule(ctx context.Context, scheduleId string) error
	BulkCreateMaintenanceSchedules(ctx context.Context, payload *domain.BulkCreateMaintenanceSchedulesPayload, createdBy string) (domain.BulkCreateMaintenanceSchedulesResponse, error)
	BulkDeleteMaintenanceSchedules(ctx context.Context, payload *domain.BulkDeleteMaintenanceSchedulesPayload) (domain.BulkDeleteMaintenanceSchedulesResponse, error)
	GetMaintenanceSchedulesPaginated(ctx context.Context, params domain.MaintenanceScheduleParams, langCode string) ([]domain.MaintenanceScheduleResponse, int64, error)
	GetMaintenanceSchedulesCursor(ctx context.Context, params domain.MaintenanceScheduleParams, langCode string) ([]domain.MaintenanceScheduleResponse, error)
	GetMaintenanceScheduleById(ctx context.Context, scheduleId string, langCode string) (domain.MaintenanceScheduleResponse, error)
	CheckMaintenanceScheduleExists(ctx context.Context, scheduleId string) (bool, error)
	CountMaintenanceSchedules(ctx context.Context, params domain.MaintenanceScheduleParams) (int64, error)
	GetMaintenanceScheduleStatistics(ctx context.Context) (domain.MaintenanceScheduleStatisticsResponse, error)
	ExportMaintenanceScheduleList(ctx context.Context, payload domain.ExportMaintenanceScheduleListPayload, params domain.MaintenanceScheduleParams, langCode string) ([]byte, string, error)
}

type MaintenanceScheduleHandler struct {
	Service MaintenanceScheduleService
}

func NewMaintenanceScheduleHandler(app fiber.Router, s MaintenanceScheduleService) {
	handler := &MaintenanceScheduleHandler{Service: s}

	schedules := app.Group("/maintenance/schedules")
	schedules.Post("/export/list",
		middleware.AuthMiddleware(),
		handler.ExportMaintenanceScheduleList,
	)
	schedules.Post("/",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.CreateMaintenanceSchedule,
	)
	schedules.Post("/bulk",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.BulkCreateMaintenanceSchedules,
	)
	schedules.Get("/", handler.GetMaintenanceSchedulesPaginated)
	schedules.Get("/cursor", handler.GetMaintenanceSchedulesCursor)
	schedules.Get("/count", handler.CountMaintenanceSchedules)
	schedules.Get("/check/:id", handler.CheckMaintenanceScheduleExists)
	schedules.Get("/statistics", handler.GetMaintenanceScheduleStatistics)
	schedules.Get("/:id", handler.GetMaintenanceScheduleById)
	schedules.Patch("/:id",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.UpdateMaintenanceSchedule,
	)
	schedules.Delete("/:id",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.DeleteMaintenanceSchedule,
	)
	schedules.Post("/bulk-delete",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.BulkDeleteMaintenanceSchedules,
	)
}

func (h *MaintenanceScheduleHandler) parseFiltersAndSort(c *fiber.Ctx) (domain.MaintenanceScheduleParams, error) {
	params := domain.MaintenanceScheduleParams{}

	// Search
	if s := c.Query("search"); s != "" {
		params.SearchQuery = &s
	}

	// Sort
	if sortBy := c.Query("sortBy"); sortBy != "" {
		sortOrder := c.Query("sortOrder", "desc")
		params.Sort = &domain.MaintenanceScheduleSortOptions{
			Field: domain.MaintenanceScheduleSortField(sortBy),
			Order: domain.SortOrder(sortOrder),
		}
	}

	// Filters
	filters := &domain.MaintenanceScheduleFilterOptions{}
	if assetID := c.Query("assetId"); assetID != "" {
		filters.AssetID = &assetID
	}
	if mtype := c.Query("maintenanceType"); mtype != "" {
		t := domain.MaintenanceScheduleType(mtype)
		filters.MaintenanceType = &t
	}
	if state := c.Query("state"); state != "" {
		st := domain.ScheduleState(state)
		filters.State = &st
	}
	if createdBy := c.Query("createdBy"); createdBy != "" {
		filters.CreatedBy = &createdBy
	}
	if fromDate := c.Query("fromDate"); fromDate != "" {
		// keep as string YYYY-MM-DD to match repo expectations
		fd := fromDate
		filters.FromDate = &fd
	}
	if toDate := c.Query("toDate"); toDate != "" {
		td := toDate
		filters.ToDate = &td
	}
	params.Filters = filters
	return params, nil
}

// *===========================MUTATION===========================*
func (h *MaintenanceScheduleHandler) BulkCreateMaintenanceSchedules(c *fiber.Ctx) error {
	var payload domain.BulkCreateMaintenanceSchedulesPayload

	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// CreatedBy from auth
	userID, ok := web.GetUserIDFromContext(c)
	if !ok {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrUserIDRequiredKey))
	}

	schedules, err := h.Service.BulkCreateMaintenanceSchedules(c.Context(), &payload, userID)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusCreated, domain.SuccessMaintenanceSchedulesBulkCreatedKey, schedules)
}

func (h *MaintenanceScheduleHandler) CreateMaintenanceSchedule(c *fiber.Ctx) error {
	var payload domain.CreateMaintenanceSchedulePayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// CreatedBy from auth
	userID, ok := web.GetUserIDFromContext(c)
	if !ok {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrUserIDRequiredKey))
	}

	schedule, err := h.Service.CreateMaintenanceSchedule(c.Context(), &payload, userID)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusCreated, domain.SuccessMaintenanceScheduleCreatedKey, schedule)
}

func (h *MaintenanceScheduleHandler) UpdateMaintenanceSchedule(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceScheduleIDRequiredKey))
	}

	var payload domain.UpdateMaintenanceSchedulePayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	schedule, err := h.Service.UpdateMaintenanceSchedule(c.Context(), id, &payload, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleUpdatedKey, schedule)
}

func (h *MaintenanceScheduleHandler) DeleteMaintenanceSchedule(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceScheduleIDRequiredKey))
	}
	if err := h.Service.DeleteMaintenanceSchedule(c.Context(), id); err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleDeletedKey, nil)
}

func (h *MaintenanceScheduleHandler) BulkDeleteMaintenanceSchedules(c *fiber.Ctx) error {
	var payload domain.BulkDeleteMaintenanceSchedulesPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	result, err := h.Service.BulkDeleteMaintenanceSchedules(c.Context(), &payload)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceSchedulesBulkDeletedKey, result)
}

// *===========================QUERY===========================*
func (h *MaintenanceScheduleHandler) GetMaintenanceSchedulesPaginated(c *fiber.Ctx) error {
	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	params.Pagination = &domain.PaginationOptions{Limit: limit, Offset: offset}

	langCode := web.GetLanguageFromContext(c)
	schedules, total, err := h.Service.GetMaintenanceSchedulesPaginated(c.Context(), params, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.SuccessWithOffsetInfo(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleRetrievedKey, schedules, int(total), limit, (offset/limit)+1)
}

func (h *MaintenanceScheduleHandler) GetMaintenanceSchedulesCursor(c *fiber.Ctx) error {
	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	cursor := c.Query("cursor")
	params.Pagination = &domain.PaginationOptions{Limit: limit, Cursor: cursor}

	langCode := web.GetLanguageFromContext(c)
	schedules, err := h.Service.GetMaintenanceSchedulesCursor(c.Context(), params, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}
	var nextCursor string
	hasNextPage := len(schedules) == limit
	if hasNextPage {
		nextCursor = schedules[len(schedules)-1].ID
	}
	return web.SuccessWithCursor(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleRetrievedKey, schedules, nextCursor, hasNextPage, limit)
}

func (h *MaintenanceScheduleHandler) GetMaintenanceScheduleById(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceScheduleIDRequiredKey))
	}
	langCode := web.GetLanguageFromContext(c)
	schedule, err := h.Service.GetMaintenanceScheduleById(c.Context(), id, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleRetrievedKey, schedule)
}

func (h *MaintenanceScheduleHandler) CheckMaintenanceScheduleExists(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceScheduleIDRequiredKey))
	}
	exists, err := h.Service.CheckMaintenanceScheduleExists(c.Context(), id)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleCountedKey, map[string]bool{"exists": exists})
}

func (h *MaintenanceScheduleHandler) CountMaintenanceSchedules(c *fiber.Ctx) error {
	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}
	count, err := h.Service.CountMaintenanceSchedules(c.Context(), params)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleCountedKey, count)
}

// ============== STATISTICS ==============
func (h *MaintenanceScheduleHandler) GetMaintenanceScheduleStatistics(c *fiber.Ctx) error {
	stats, err := h.Service.GetMaintenanceScheduleStatistics(c.Context())
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceScheduleStatisticsRetrievedKey, stats)
}

// *===========================EXPORT===========================*
func (h *MaintenanceScheduleHandler) ExportMaintenanceScheduleList(c *fiber.Ctx) error {
	var payload domain.ExportMaintenanceScheduleListPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	langCode := web.GetLanguageFromContext(c)
	fileBytes, filename, err := h.Service.ExportMaintenanceScheduleList(c.Context(), payload, params, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	// Set appropriate content type and headers
	var contentType string
	switch payload.Format {
	case domain.ExportFormatPDF:
		contentType = "application/pdf"
	case domain.ExportFormatExcel:
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}

	c.Set("Content-Type", contentType)
	c.Set("Content-Disposition", "attachment; filename="+filename)

	return c.Send(fileBytes)
}
