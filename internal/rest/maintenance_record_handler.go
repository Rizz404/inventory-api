package rest

import (
	"context"
	"strconv"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/rest/middleware"
	"github.com/Rizz404/inventory-api/internal/web"
	"github.com/gofiber/fiber/v2"
)

// MaintenanceRecordService business operations
type MaintenanceRecordService interface {
	CreateMaintenanceRecord(ctx context.Context, payload *domain.CreateMaintenanceRecordPayload, performedBy string) (domain.MaintenanceRecordResponse, error)
	UpdateMaintenanceRecord(ctx context.Context, recordId string, payload *domain.UpdateMaintenanceRecordPayload, langCode string) (domain.MaintenanceRecordResponse, error)
	DeleteMaintenanceRecord(ctx context.Context, recordId string) error
	BulkCreateMaintenanceRecords(ctx context.Context, payload *domain.BulkCreateMaintenanceRecordsPayload, performedBy string) (domain.BulkCreateMaintenanceRecordsResponse, error)
	BulkDeleteMaintenanceRecords(ctx context.Context, payload *domain.BulkDeleteMaintenanceRecordsPayload) (domain.BulkDeleteMaintenanceRecordsResponse, error)
	GetMaintenanceRecordsPaginated(ctx context.Context, params domain.MaintenanceRecordParams, langCode string) ([]domain.MaintenanceRecordResponse, int64, error)
	GetMaintenanceRecordsCursor(ctx context.Context, params domain.MaintenanceRecordParams, langCode string) ([]domain.MaintenanceRecordResponse, error)
	GetMaintenanceRecordById(ctx context.Context, recordId string, langCode string) (domain.MaintenanceRecordResponse, error)
	CheckMaintenanceRecordExists(ctx context.Context, recordId string) (bool, error)
	CountMaintenanceRecords(ctx context.Context, params domain.MaintenanceRecordParams) (int64, error)
	GetMaintenanceRecordStatistics(ctx context.Context) (domain.MaintenanceRecordStatisticsResponse, error)
	ExportMaintenanceRecordList(ctx context.Context, payload domain.ExportMaintenanceRecordListPayload, params domain.MaintenanceRecordParams, langCode string) ([]byte, string, error)
}

type MaintenanceRecordHandler struct {
	Service MaintenanceRecordService
}

func NewMaintenanceRecordHandler(app fiber.Router, s MaintenanceRecordService) {
	handler := &MaintenanceRecordHandler{Service: s}

	records := app.Group("/maintenance/records")
	records.Post("/export/list",
		middleware.AuthMiddleware(),
		handler.ExportMaintenanceRecordList,
	)
	records.Post("/",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.CreateMaintenanceRecord,
	)
	records.Post("/bulk",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.BulkCreateMaintenanceRecords,
	)
	records.Get("/", handler.GetMaintenanceRecordsPaginated)
	records.Get("/cursor", handler.GetMaintenanceRecordsCursor)
	records.Get("/count", handler.CountMaintenanceRecords)
	records.Get("/check/:id", handler.CheckMaintenanceRecordExists)
	records.Get("/statistics", handler.GetMaintenanceRecordStatistics)
	records.Get("/:id", handler.GetMaintenanceRecordById)
	records.Patch("/:id",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.UpdateMaintenanceRecord,
	)
	records.Delete("/:id",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.DeleteMaintenanceRecord,
	)
	records.Post("/bulk-delete",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin, domain.RoleStaff),
		handler.BulkDeleteMaintenanceRecords,
	)
}

func (h *MaintenanceRecordHandler) parseFiltersAndSort(c *fiber.Ctx) (domain.MaintenanceRecordParams, error) {
	params := domain.MaintenanceRecordParams{}

	// Search
	if s := c.Query("search"); s != "" {
		params.SearchQuery = &s
	}

	// Sort
	if sortBy := c.Query("sortBy"); sortBy != "" {
		sortOrder := c.Query("sortOrder", "desc")
		params.Sort = &domain.MaintenanceRecordSortOptions{
			Field: domain.MaintenanceRecordSortField(sortBy),
			Order: domain.SortOrder(sortOrder),
		}
	}

	// Filters
	filters := &domain.MaintenanceRecordFilterOptions{}
	if assetID := c.Query("assetId"); assetID != "" {
		filters.AssetID = &assetID
	}
	if scheduleID := c.Query("scheduleId"); scheduleID != "" {
		filters.ScheduleID = &scheduleID
	}
	if performedByUser := c.Query("performedByUser"); performedByUser != "" {
		filters.PerformedByUser = &performedByUser
	}
	if vendorName := c.Query("vendorName"); vendorName != "" {
		filters.VendorName = &vendorName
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
func (h *MaintenanceRecordHandler) BulkCreateMaintenanceRecords(c *fiber.Ctx) error {
	var payload domain.BulkCreateMaintenanceRecordsPayload

	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// User performing maintenance (if authenticated)
	userID, _ := web.GetUserIDFromContext(c)
	records, err := h.Service.BulkCreateMaintenanceRecords(c.Context(), &payload, userID)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusCreated, domain.SuccessMaintenanceRecordsBulkCreatedKey, records)
}

func (h *MaintenanceRecordHandler) CreateMaintenanceRecord(c *fiber.Ctx) error {
	var payload domain.CreateMaintenanceRecordPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// User performing maintenance (if authenticated)
	userID, _ := web.GetUserIDFromContext(c)
	record, err := h.Service.CreateMaintenanceRecord(c.Context(), &payload, userID)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusCreated, domain.SuccessMaintenanceRecordCreatedKey, record)
}

func (h *MaintenanceRecordHandler) UpdateMaintenanceRecord(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceRecordIDRequiredKey))
	}

	var payload domain.UpdateMaintenanceRecordPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	record, err := h.Service.UpdateMaintenanceRecord(c.Context(), id, &payload, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceRecordUpdatedKey, record)
}

func (h *MaintenanceRecordHandler) DeleteMaintenanceRecord(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceRecordIDRequiredKey))
	}
	if err := h.Service.DeleteMaintenanceRecord(c.Context(), id); err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceRecordDeletedKey, nil)
}

func (h *MaintenanceRecordHandler) BulkDeleteMaintenanceRecords(c *fiber.Ctx) error {
	var payload domain.BulkDeleteMaintenanceRecordsPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	result, err := h.Service.BulkDeleteMaintenanceRecords(c.Context(), &payload)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceRecordsBulkDeletedKey, result)
}

// *===========================QUERY===========================*
func (h *MaintenanceRecordHandler) GetMaintenanceRecordsPaginated(c *fiber.Ctx) error {
	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	params.Pagination = &domain.PaginationOptions{Limit: limit, Offset: offset}

	langCode := web.GetLanguageFromContext(c)
	records, total, err := h.Service.GetMaintenanceRecordsPaginated(c.Context(), params, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.SuccessWithOffsetInfo(c, fiber.StatusOK, domain.SuccessMaintenanceRecordRetrievedKey, records, int(total), limit, (offset/limit)+1)
}

func (h *MaintenanceRecordHandler) GetMaintenanceRecordsCursor(c *fiber.Ctx) error {
	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	cursor := c.Query("cursor")
	params.Pagination = &domain.PaginationOptions{Limit: limit, Cursor: cursor}

	langCode := web.GetLanguageFromContext(c)
	records, err := h.Service.GetMaintenanceRecordsCursor(c.Context(), params, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}
	var nextCursor string
	hasNextPage := len(records) == limit
	if hasNextPage {
		nextCursor = records[len(records)-1].ID
	}
	return web.SuccessWithCursor(c, fiber.StatusOK, domain.SuccessMaintenanceRecordRetrievedKey, records, nextCursor, hasNextPage, limit)
}

func (h *MaintenanceRecordHandler) GetMaintenanceRecordById(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceRecordIDRequiredKey))
	}
	langCode := web.GetLanguageFromContext(c)
	record, err := h.Service.GetMaintenanceRecordById(c.Context(), id, langCode)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceRecordRetrievedKey, record)
}

func (h *MaintenanceRecordHandler) CheckMaintenanceRecordExists(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrMaintenanceRecordIDRequiredKey))
	}
	exists, err := h.Service.CheckMaintenanceRecordExists(c.Context(), id)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceRecordCountedKey, map[string]bool{"exists": exists})
}

func (h *MaintenanceRecordHandler) CountMaintenanceRecords(c *fiber.Ctx) error {
	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}
	count, err := h.Service.CountMaintenanceRecords(c.Context(), params)
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceRecordCountedKey, count)
}

// ============== STATISTICS ==============
func (h *MaintenanceRecordHandler) GetMaintenanceRecordStatistics(c *fiber.Ctx) error {
	stats, err := h.Service.GetMaintenanceRecordStatistics(c.Context())
	if err != nil {
		return web.HandleError(c, err)
	}
	return web.Success(c, fiber.StatusOK, domain.SuccessMaintenanceRecordStatisticsRetrievedKey, stats)
}

// *===========================EXPORT===========================*
func (h *MaintenanceRecordHandler) ExportMaintenanceRecordList(c *fiber.Ctx) error {
	var payload domain.ExportMaintenanceRecordListPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	params, err := h.parseFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	langCode := web.GetLanguageFromContext(c)
	fileBytes, filename, err := h.Service.ExportMaintenanceRecordList(c.Context(), payload, params, langCode)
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
