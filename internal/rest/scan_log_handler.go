package rest

import (
	"context"
	"strconv"
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/rest/middleware"
	"github.com/Rizz404/inventory-api/internal/web"
	"github.com/gofiber/fiber/v2"
)

// * ScanLogService interface defines the contract for scan log business operations
type ScanLogService interface {
	// * MUTATION
	CreateScanLog(ctx context.Context, payload *domain.CreateScanLogPayload, scannedBy string) (domain.ScanLogResponse, error)
	DeleteScanLog(ctx context.Context, scanLogId string) error
	BulkCreateScanLogs(ctx context.Context, payload *domain.BulkCreateScanLogsPayload, scannedBy string) (domain.BulkCreateScanLogsResponse, error)
	BulkDeleteScanLogs(ctx context.Context, payload *domain.BulkDeleteScanLogsPayload) (domain.BulkDeleteScanLogsResponse, error)

	// * QUERY
	GetScanLogsPaginated(ctx context.Context, params domain.ScanLogParams) ([]domain.ScanLogResponse, int64, error)
	GetScanLogsCursor(ctx context.Context, params domain.ScanLogParams) ([]domain.ScanLogResponse, error)
	GetScanLogById(ctx context.Context, scanLogId string) (domain.ScanLogResponse, error)
	GetScanLogsByAssetId(ctx context.Context, assetId string, params domain.ScanLogParams) ([]domain.ScanLogResponse, error)
	GetScanLogsByUserId(ctx context.Context, userId string, params domain.ScanLogParams) ([]domain.ScanLogResponse, error)
	CheckScanLogExists(ctx context.Context, scanLogId string) (bool, error)
	CountScanLogs(ctx context.Context, params domain.ScanLogParams) (int64, error)
	GetScanLogStatistics(ctx context.Context) (domain.ScanLogStatisticsResponse, error)
	ExportScanLogList(ctx context.Context, payload domain.ExportScanLogListPayload, params domain.ScanLogParams, langCode string) ([]byte, string, error)
}

type ScanLogHandler struct {
	Service ScanLogService
}

func NewScanLogHandler(app fiber.Router, s ScanLogService) {
	handler := &ScanLogHandler{
		Service: s,
	}

	// * Bisa di group
	// ! routenya bisa tabrakan hati-hati
	scanLogs := app.Group("/scan-logs")

	// * Create
	scanLogs.Post("/export/list",
		middleware.AuthMiddleware(),
		handler.ExportScanLogList,
	)
	scanLogs.Post("/",
		middleware.AuthMiddleware(),
		handler.CreateScanLog,
	)
	scanLogs.Post("/bulk",
		middleware.AuthMiddleware(),
		handler.BulkCreateScanLogs,
	)

	scanLogs.Get("/", handler.GetScanLogsPaginated)
	scanLogs.Get("/statistics", handler.GetScanLogStatistics)
	scanLogs.Get("/cursor", handler.GetScanLogsCursor)
	scanLogs.Get("/count", handler.CountScanLogs)
	scanLogs.Get("/user/:userId", handler.GetScanLogsByUserId)
	scanLogs.Get("/asset/:assetId", handler.GetScanLogsByAssetId)
	scanLogs.Get("/check/:id", handler.CheckScanLogExists)
	scanLogs.Get("/:id", handler.GetScanLogById)
	scanLogs.Delete("/:id",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin),
		handler.DeleteScanLog,
	)
	scanLogs.Post("/bulk-delete",
		middleware.AuthMiddleware(),
		middleware.AuthorizeRole(domain.RoleAdmin),
		handler.BulkDeleteScanLogs,
	)
}

func (h *ScanLogHandler) parseScanLogFiltersAndSort(c *fiber.Ctx) (domain.ScanLogParams, error) {
	params := domain.ScanLogParams{}

	// * Parse search query
	search := c.Query("search")
	if search != "" {
		params.SearchQuery = &search
	}

	// * Parse sorting options
	sortBy := c.Query("sortBy")
	if sortBy != "" {
		sortOrder := c.Query("sortOrder", "desc")
		params.Sort = &domain.ScanLogSortOptions{
			Field: domain.ScanLogSortField(sortBy),
			Order: domain.SortOrder(sortOrder),
		}
	}

	// * Parse filtering options
	filters := &domain.ScanLogFilterOptions{}

	// * Parse scan method filter
	if scanMethod := c.Query("scanMethod"); scanMethod != "" {
		method := domain.ScanMethodType(scanMethod)
		filters.ScanMethod = &method
	}

	// * Parse scan result filter
	if scanResult := c.Query("scanResult"); scanResult != "" {
		result := domain.ScanResultType(scanResult)
		filters.ScanResult = &result
	}

	// * Parse scanned by filter
	if scannedBy := c.Query("scannedBy"); scannedBy != "" {
		filters.ScannedBy = &scannedBy
	}

	// * Parse asset ID filter
	if assetId := c.Query("assetId"); assetId != "" {
		filters.AssetID = &assetId
	}

	// * Parse date range filters
	if dateFrom := c.Query("dateFrom"); dateFrom != "" {
		if parsedDate, err := time.ParseInLocation("2006-01-02", dateFrom, time.UTC); err == nil {
			filters.DateFrom = &parsedDate
		}
	}

	if dateTo := c.Query("dateTo"); dateTo != "" {
		if parsedDate, err := time.ParseInLocation("2006-01-02", dateTo, time.UTC); err == nil {
			filters.DateTo = &parsedDate
		}
	}

	// * Parse coordinates filter
	if hasCoordinates := c.Query("hasCoordinates"); hasCoordinates != "" {
		if hasCoords, err := strconv.ParseBool(hasCoordinates); err == nil {
			filters.HasCoordinates = &hasCoords
		}
	}

	params.Filters = filters

	return params, nil
}

// *===========================MUTATION===========================*
func (h *ScanLogHandler) BulkCreateScanLogs(c *fiber.Ctx) error {
	var payload domain.BulkCreateScanLogsPayload

	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// * Get user ID from auth context
	userId, ok := web.GetUserIDFromContext(c)
	if !ok {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrUserIDRequiredKey))
	}

	scanLogs, err := h.Service.BulkCreateScanLogs(c.Context(), &payload, userId)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusCreated, domain.SuccessScanLogsBulkCreatedKey, scanLogs)
}

func (h *ScanLogHandler) CreateScanLog(c *fiber.Ctx) error {
	var payload domain.CreateScanLogPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	// * Get user ID from auth context
	userId, ok := web.GetUserIDFromContext(c)
	if !ok {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrUserIDRequiredKey))
	}

	scanLog, err := h.Service.CreateScanLog(c.Context(), &payload, userId)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusCreated, domain.SuccessScanLogCreatedKey, scanLog)
}

func (h *ScanLogHandler) DeleteScanLog(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrScanLogIDRequiredKey))
	}

	err := h.Service.DeleteScanLog(c.Context(), id)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogDeletedKey, nil)
}

func (h *ScanLogHandler) BulkDeleteScanLogs(c *fiber.Ctx) error {
	var payload domain.BulkDeleteScanLogsPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	result, err := h.Service.BulkDeleteScanLogs(c.Context(), &payload)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogsBulkDeletedKey, result)
}

// *===========================QUERY===========================*
func (h *ScanLogHandler) GetScanLogsPaginated(c *fiber.Ctx) error {
	params, err := h.parseScanLogFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	params.Pagination = &domain.PaginationOptions{Limit: limit, Offset: offset}

	scanLogs, total, err := h.Service.GetScanLogsPaginated(c.Context(), params)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.SuccessWithOffsetInfo(c, fiber.StatusOK, domain.SuccessScanLogRetrievedKey, scanLogs, int(total), limit, (offset/limit)+1)
}

func (h *ScanLogHandler) GetScanLogsCursor(c *fiber.Ctx) error {
	params, err := h.parseScanLogFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	cursor := c.Query("cursor")
	params.Pagination = &domain.PaginationOptions{Limit: limit, Cursor: cursor}

	scanLogs, err := h.Service.GetScanLogsCursor(c.Context(), params)
	if err != nil {
		return web.HandleError(c, err)
	}

	var nextCursor string
	hasNextPage := len(scanLogs) == limit
	if hasNextPage {
		nextCursor = scanLogs[len(scanLogs)-1].ID
	}

	return web.SuccessWithCursor(c, fiber.StatusOK, domain.SuccessScanLogRetrievedKey, scanLogs, nextCursor, hasNextPage, limit)
}

func (h *ScanLogHandler) GetScanLogById(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrScanLogIDRequiredKey))
	}

	scanLog, err := h.Service.GetScanLogById(c.Context(), id)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogRetrievedKey, scanLog)
}

func (h *ScanLogHandler) GetScanLogsByAssetId(c *fiber.Ctx) error {
	assetId := c.Params("assetId")
	if assetId == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrAssetIDRequiredKey))
	}

	params, err := h.parseScanLogFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	// * Apply pagination for asset scan logs
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	params.Pagination = &domain.PaginationOptions{Limit: limit, Offset: offset}

	scanLogs, err := h.Service.GetScanLogsByAssetId(c.Context(), assetId, params)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogRetrievedKey, scanLogs)
}

func (h *ScanLogHandler) GetScanLogsByUserId(c *fiber.Ctx) error {
	userId := c.Params("userId")
	if userId == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrUserIDRequiredKey))
	}

	params, err := h.parseScanLogFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	// * Apply pagination for user scan logs
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	params.Pagination = &domain.PaginationOptions{Limit: limit, Offset: offset}

	scanLogs, err := h.Service.GetScanLogsByUserId(c.Context(), userId, params)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogRetrievedKey, scanLogs)
}

func (h *ScanLogHandler) CheckScanLogExists(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return web.HandleError(c, domain.ErrBadRequestWithKey(domain.ErrScanLogIDRequiredKey))
	}

	exists, err := h.Service.CheckScanLogExists(c.Context(), id)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogExistenceCheckedKey, map[string]bool{"exists": exists})
}

func (h *ScanLogHandler) CountScanLogs(c *fiber.Ctx) error {
	params, err := h.parseScanLogFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	count, err := h.Service.CountScanLogs(c.Context(), params)
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogCountedKey, count)
}

func (h *ScanLogHandler) GetScanLogStatistics(c *fiber.Ctx) error {
	stats, err := h.Service.GetScanLogStatistics(c.Context())
	if err != nil {
		return web.HandleError(c, err)
	}

	return web.Success(c, fiber.StatusOK, domain.SuccessScanLogStatisticsRetrievedKey, stats)
}

// *===========================EXPORT===========================*
func (h *ScanLogHandler) ExportScanLogList(c *fiber.Ctx) error {
	var payload domain.ExportScanLogListPayload
	if err := web.ParseAndValidate(c, &payload); err != nil {
		return web.HandleError(c, err)
	}

	params, err := h.parseScanLogFiltersAndSort(c)
	if err != nil {
		return web.HandleError(c, domain.ErrBadRequest(err.Error()))
	}

	// * Get language from headers
	langCode := web.GetLanguageFromContext(c)

	fileBytes, filename, err := h.Service.ExportScanLogList(c.Context(), payload, params, langCode)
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
