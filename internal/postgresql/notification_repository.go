package postgresql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/Rizz404/inventory-api/internal/postgresql/mapper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{
		db: db,
	}
}

func (r *NotificationRepository) applyNotificationFilters(db *gorm.DB, filters *domain.NotificationFilterOptions) *gorm.DB {
	if filters == nil {
		return db
	}

	if filters.UserID != nil {
		db = db.Where("n.user_id = ?", filters.UserID)
	}
	if filters.RelatedEntityType != nil {
		db = db.Where("n.related_entity_type = ?", filters.RelatedEntityType)
	}
	if filters.RelatedEntityID != nil {
		db = db.Where("n.related_entity_id = ?", filters.RelatedEntityID)
	}
	if filters.RelatedAssetID != nil {
		db = db.Where("n.related_asset_id = ?", filters.RelatedAssetID)
	}
	if filters.Type != nil {
		db = db.Where("n.type = ?", filters.Type)
	}
	if filters.Priority != nil {
		db = db.Where("n.priority = ?", filters.Priority)
	}
	if filters.IsRead != nil {
		db = db.Where("n.is_read = ?", filters.IsRead)
	}
	return db
}

// applyNotificationSearch matches any translated title/message. An id subquery keeps one row per
// notification and leaves the outer SELECT/ORDER BY free (no DISTINCT, no translation join).
func (r *NotificationRepository) applyNotificationSearch(db *gorm.DB, search *string) *gorm.DB {
	if search == nil || *search == "" {
		return db
	}
	searchPattern := "%" + *search + "%"
	subQuery := r.db.Table("notification_translations nt").
		Select("nt.notification_id").
		Where("nt.title ILIKE ? OR nt.message ILIKE ?", searchPattern, searchPattern)
	return db.Where("n.id IN (?)", subQuery)
}

func (r *NotificationRepository) applyNotificationSorts(db *gorm.DB, sort *domain.NotificationSortOptions, langCode string) *gorm.DB {
	if sort == nil || sort.Field == "" {
		return db.Order("n.created_at DESC")
	}

	return db.Order(fmt.Sprintf("%s %s", r.notificationSortExpr(sort, langCode), sortDirection(sort.Order)))
}

func (r *NotificationRepository) notificationSortExpr(sort *domain.NotificationSortOptions, langCode string) string {
	if sort.Field == domain.NotificationSortByTitle || sort.Field == domain.NotificationSortByMessage {
		// Use subquery for sorting by translation; column comes from a fixed set.
		column := "title"
		if sort.Field == domain.NotificationSortByMessage {
			column = "message"
		}
		return fmt.Sprintf("(SELECT %s FROM notification_translations WHERE notification_id = n.id AND lang_code = '%s' LIMIT 1)", column, safeLangCode(langCode))
	}

	// Map camelCase sort field to snake_case database column
	return mapper.MapNotificationSortFieldToColumn(sort.Field)
}

// *===========================MUTATION===========================*
func (r *NotificationRepository) CreateNotification(ctx context.Context, payload *domain.Notification) (domain.Notification, error) {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return domain.Notification{}, domain.ErrInternal(tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// Create notification
	modelNotification := mapper.ToModelNotificationForCreate(payload)
	if err := tx.Create(&modelNotification).Error; err != nil {
		tx.Rollback()
		return domain.Notification{}, domain.ErrInternal(err)
	}

	// Create translations
	for _, translation := range payload.Translations {
		modelTranslation := mapper.ToModelNotificationTranslationForCreate(modelNotification.ID.String(), &translation)
		if err := tx.Create(&modelTranslation).Error; err != nil {
			tx.Rollback()
			return domain.Notification{}, domain.ErrInternal(err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return domain.Notification{}, domain.ErrInternal(err)
	}

	// Return created notification with translations (no need to query again)
	// GORM has already filled the model with created data including ID and timestamps
	domainNotification := mapper.ToDomainNotification(&modelNotification)
	// Add translations manually since they were created separately
	for _, translation := range payload.Translations {
		domainNotification.Translations = append(domainNotification.Translations, domain.NotificationTranslation{
			LangCode: translation.LangCode,
			Title:    translation.Title,
			Message:  translation.Message,
		})
	}
	return domainNotification, nil
}

func (r *NotificationRepository) BulkCreateNotifications(ctx context.Context, notifications []domain.Notification) ([]domain.Notification, error) {
	if len(notifications) == 0 {
		return []domain.Notification{}, nil
	}

	models := make([]*model.Notification, len(notifications))
	for i := range notifications {
		m := mapper.ToModelNotificationForCreate(&notifications[i])
		models[i] = &m
	}

	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, domain.ErrInternal(tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := tx.
		Omit(clause.Associations).
		Session(&gorm.Session{CreateBatchSize: 500}).
		Create(&models).Error; err != nil {
		tx.Rollback()
		return nil, domain.ErrInternal(err)
	}

	// Build translations batch
	var translations []model.NotificationTranslation
	for i := range models {
		n := notifications[i]
		for _, t := range n.Translations {
			mt := mapper.ToModelNotificationTranslationForCreate(models[i].ID.String(), &t)
			translations = append(translations, mt)
		}
	}
	if len(translations) > 0 {
		if err := tx.Session(&gorm.Session{CreateBatchSize: 500}).Create(&translations).Error; err != nil {
			tx.Rollback()
			return nil, domain.ErrInternal(err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, domain.ErrInternal(err)
	}

	created := make([]domain.Notification, len(models))
	for i := range models {
		created[i] = mapper.ToDomainNotification(models[i])
		// attach translations from input for response consistency
		for _, t := range notifications[i].Translations {
			created[i].Translations = append(created[i].Translations, domain.NotificationTranslation{
				LangCode: t.LangCode,
				Title:    t.Title,
				Message:  t.Message,
			})
		}
	}
	return created, nil
}

func (r *NotificationRepository) UpdateNotification(ctx context.Context, notificationId string, payload *domain.UpdateNotificationPayload) (domain.Notification, error) {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return domain.Notification{}, domain.ErrInternal(tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// Update notification basic info
	updates := mapper.ToModelNotificationUpdateMap(payload)
	if len(updates) > 0 {
		if err := tx.Model(&model.Notification{}).Where("id = ?", notificationId).Updates(updates).Error; err != nil {
			tx.Rollback()
			return domain.Notification{}, domain.ErrInternal(err)
		}
	}

	// Update translations if provided
	if len(payload.Translations) > 0 {
		for _, translationPayload := range payload.Translations {
			var existingTranslation model.NotificationTranslation
			err := tx.Where("notification_id = ? AND lang_code = ?", notificationId, translationPayload.LangCode).
				First(&existingTranslation).Error

			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// Create new translation
					newTranslation := mapper.ToModelNotificationTranslationForCreate(notificationId, &domain.NotificationTranslation{
						LangCode: translationPayload.LangCode,
						Title:    translationPayload.Title,
						Message:  translationPayload.Message,
					})
					if err := tx.Create(&newTranslation).Error; err != nil {
						tx.Rollback()
						return domain.Notification{}, domain.ErrInternal(err)
					}
				} else {
					tx.Rollback()
					return domain.Notification{}, domain.ErrInternal(err)
				}
			} else {
				// Update existing translation
				existingTranslation.Title = translationPayload.Title
				existingTranslation.Message = translationPayload.Message
				if err := tx.Save(&existingTranslation).Error; err != nil {
					tx.Rollback()
					return domain.Notification{}, domain.ErrInternal(err)
				}
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return domain.Notification{}, domain.ErrInternal(err)
	}

	// Fetch updated notification with translations
	return r.GetNotificationById(ctx, notificationId)
}

func (r *NotificationRepository) DeleteNotification(ctx context.Context, notificationId string) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return domain.ErrInternal(tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// Delete translations first (foreign key constraint)
	if err := tx.Delete(&model.NotificationTranslation{}, "notification_id = ?", notificationId).Error; err != nil {
		tx.Rollback()
		return domain.ErrInternal(err)
	}

	// Delete notification
	if res := tx.Delete(&model.Notification{}, "id = ?", notificationId); res.Error != nil {
		tx.Rollback()
		return domain.ErrInternal(res.Error)
	} else if res.RowsAffected == 0 {
		tx.Rollback()
		return domain.ErrNotFound("notification")
	}

	if err := tx.Commit().Error; err != nil {
		return domain.ErrInternal(err)
	}

	return nil
}

func (r *NotificationRepository) BulkDeleteNotifications(ctx context.Context, notificationIds []string) (domain.BulkDeleteNotifications, error) {
	result := domain.BulkDeleteNotifications{
		RequestedIDS: notificationIds,
		DeletedIDS:   []string{},
	}

	if len(notificationIds) == 0 {
		return result, nil
	}

	// First, find which notifications actually exist
	var existingNotifications []model.Notification
	if err := r.db.WithContext(ctx).Select("id").Where("id IN ?", notificationIds).Find(&existingNotifications).Error; err != nil {
		return result, domain.ErrInternal(err)
	}

	// Collect existing notification IDs
	existingIds := make([]string, 0, len(existingNotifications))
	for _, notification := range existingNotifications {
		existingIds = append(existingIds, notification.ID.String())
	}

	// If no notifications exist, return early
	if len(existingIds) == 0 {
		return result, nil
	}

	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return result, domain.ErrInternal(tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// Delete translations first (foreign key constraint)
	if err := tx.Delete(&model.NotificationTranslation{}, "notification_id IN ?", existingIds).Error; err != nil {
		tx.Rollback()
		return result, domain.ErrInternal(err)
	}

	// Delete notifications
	if err := tx.Delete(&model.Notification{}, "id IN ?", existingIds).Error; err != nil {
		tx.Rollback()
		return result, domain.ErrInternal(err)
	}

	if err := tx.Commit().Error; err != nil {
		return result, domain.ErrInternal(err)
	}

	result.DeletedIDS = existingIds
	return result, nil
}

// *===========================QUERY===========================*
func (r *NotificationRepository) GetNotificationsPaginated(ctx context.Context, params domain.NotificationParams, langCode string) ([]domain.Notification, error) {
	var notifications []model.Notification
	db := r.db.WithContext(ctx).
		Table("notifications n").
		Preload("Translations")

	db = r.applyNotificationSearch(db, params.SearchQuery)

	// Apply filters
	db = r.applyNotificationFilters(db, params.Filters)

	// Apply sorting
	db = r.applyNotificationSorts(db, params.Sort, langCode)

	// Apply pagination
	if params.Pagination != nil {
		if params.Pagination.Limit > 0 {
			db = db.Limit(params.Pagination.Limit)
		}
		if params.Pagination.Offset > 0 {
			db = db.Offset(params.Pagination.Offset)
		}
	}

	if err := db.Find(&notifications).Error; err != nil {
		return nil, domain.ErrInternal(err)
	}

	// Convert to domain notifications
	return mapper.ToDomainNotifications(notifications), nil
}

func (r *NotificationRepository) GetNotificationsCursor(ctx context.Context, params domain.NotificationParams, langCode string) ([]domain.Notification, error) {
	var notifications []model.Notification
	db := r.db.WithContext(ctx).
		Table("notifications n").
		Preload("Translations")

	db = r.applyNotificationSearch(db, params.SearchQuery)

	// Apply filters
	db = r.applyNotificationFilters(db, params.Filters)

	// Apply sorting - keyset order: sort expr NULLS LAST, then ID DESC (ULID = newer = larger)
	sortExpr, dir := "", ""
	if params.Sort != nil && params.Sort.Field != "" {
		sortExpr, dir = r.notificationSortExpr(params.Sort, langCode), sortDirection(params.Sort.Order)
		db = db.Order(sortExpr + " " + dir + " NULLS LAST")
	}
	db = db.Order("n.id DESC")

	// Apply cursor-based pagination
	if params.Pagination != nil {
		if params.Pagination.Cursor != "" {
			var found bool
			var err error
			db, found, err = applyCursor(db, r.db.WithContext(ctx), "notifications n", "n.id", sortExpr, dir, params.Pagination.Cursor)
			if err != nil {
				return nil, domain.ErrInternal(err)
			}
			if !found {
				return []domain.Notification{}, nil
			}
		}
		if params.Pagination.Limit > 0 {
			db = db.Limit(params.Pagination.Limit)
		}
	}

	if err := db.Find(&notifications).Error; err != nil {
		return nil, domain.ErrInternal(err)
	}

	// Convert to domain notifications
	return mapper.ToDomainNotifications(notifications), nil
}

func (r *NotificationRepository) GetNotificationById(ctx context.Context, notificationId string) (domain.Notification, error) {
	var notification model.Notification

	err := r.db.WithContext(ctx).
		Table("notifications n").
		Preload("Translations").
		First(&notification, "id = ?", notificationId).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Notification{}, domain.ErrNotFound("notification")
		}
		return domain.Notification{}, domain.ErrInternal(err)
	}

	return mapper.ToDomainNotification(&notification), nil
}

func (r *NotificationRepository) CheckNotificationExist(ctx context.Context, notificationId string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Notification{}).Where("id = ?", notificationId).Count(&count).Error
	if err != nil {
		return false, domain.ErrInternal(err)
	}
	return count > 0, nil
}

func (r *NotificationRepository) CountNotifications(ctx context.Context, params domain.NotificationParams) (int64, error) {
	var count int64
	db := r.db.WithContext(ctx).Table("notifications n")

	needsJoin := params.SearchQuery != nil && *params.SearchQuery != ""

	if needsJoin {
		searchPattern := "%" + *params.SearchQuery + "%"
		db = db.Joins("LEFT JOIN notification_translations nt ON n.id = nt.notification_id").
			Where("nt.title ILIKE ? OR nt.message ILIKE ?", searchPattern, searchPattern).
			Distinct("n.id")
	}

	// Apply filters
	db = r.applyNotificationFilters(db, params.Filters)

	if err := db.Count(&count).Error; err != nil {
		return 0, domain.ErrInternal(err)
	}
	return count, nil
}

func (r *NotificationRepository) GetNotificationStatistics(ctx context.Context) (domain.NotificationStatistics, error) {
	var stats domain.NotificationStatistics

	// Get total notification count
	var totalCount int64
	if err := r.db.WithContext(ctx).Model(&model.Notification{}).Count(&totalCount).Error; err != nil {
		return domain.NotificationStatistics{}, domain.ErrInternal(err)
	}
	stats.Total.Count = int(totalCount)

	// Get type statistics
	var typeStats []struct {
		Type  domain.NotificationType `json:"type"`
		Count int64                   `json:"count"`
	}
	if err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Select("type, COUNT(*) as count").
		Group("type").
		Find(&typeStats).Error; err != nil {
		return domain.NotificationStatistics{}, domain.ErrInternal(err)
	}

	for _, ts := range typeStats {
		switch ts.Type {
		case domain.NotificationTypeMaintenance:
			stats.ByType.Maintenance = int(ts.Count)
		case domain.NotificationTypeWarranty:
			stats.ByType.Warranty = int(ts.Count)
		case domain.NotificationTypeIssue:
			stats.ByType.Issue = int(ts.Count)
		case domain.NotificationTypeMovement:
			stats.ByType.Movement = int(ts.Count)
		case domain.NotificationTypeStatusChange:
			stats.ByType.StatusChange = int(ts.Count)
		case domain.NotificationTypeLocationChange:
			stats.ByType.LocationChange = int(ts.Count)
		case domain.NotificationTypeCategoryChange:
			stats.ByType.CategoryChange = int(ts.Count)
		}
	}

	// Get status statistics
	var readCount, unreadCount int64
	if err := r.db.WithContext(ctx).Model(&model.Notification{}).Where("is_read = ?", true).Count(&readCount).Error; err != nil {
		return domain.NotificationStatistics{}, domain.ErrInternal(err)
	}
	if err := r.db.WithContext(ctx).Model(&model.Notification{}).Where("is_read = ?", false).Count(&unreadCount).Error; err != nil {
		return domain.NotificationStatistics{}, domain.ErrInternal(err)
	}

	stats.ByStatus.Read = int(readCount)
	stats.ByStatus.Unread = int(unreadCount)

	// Get creation trends (last 30 days)
	var creationTrends []struct {
		Date  time.Time `json:"date"`
		Count int64     `json:"count"`
	}
	if err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("created_at >= ?", time.Now().UTC().AddDate(0, 0, -30)).
		Group("DATE(created_at)").
		Order("date DESC").
		Find(&creationTrends).Error; err != nil {
		return domain.NotificationStatistics{}, domain.ErrInternal(err)
	}

	stats.CreationTrends = make([]domain.NotificationCreationTrend, len(creationTrends))
	for i, ct := range creationTrends {
		stats.CreationTrends[i] = domain.NotificationCreationTrend{
			Date:  ct.Date,
			Count: int(ct.Count),
		}
	}

	// Calculate summary statistics
	stats.Summary.TotalNotifications = int(totalCount)

	if totalCount > 0 {
		stats.Summary.ReadPercentage = float64(readCount) / float64(totalCount) * 100
		stats.Summary.UnreadPercentage = float64(unreadCount) / float64(totalCount) * 100
	}

	// Find most common type
	mostCommonCount := 0
	mostCommonType := ""
	if stats.ByType.Maintenance > mostCommonCount {
		mostCommonCount = stats.ByType.Maintenance
		mostCommonType = "MAINTENANCE"
	}
	if stats.ByType.Warranty > mostCommonCount {
		mostCommonCount = stats.ByType.Warranty
		mostCommonType = "WARRANTY"
	}
	if stats.ByType.Issue > mostCommonCount {
		mostCommonCount = stats.ByType.Issue
		mostCommonType = "ISSUE"
	}
	if stats.ByType.Movement > mostCommonCount {
		mostCommonCount = stats.ByType.Movement
		mostCommonType = "MOVEMENT"
	}
	if stats.ByType.StatusChange > mostCommonCount {
		mostCommonCount = stats.ByType.StatusChange
		mostCommonType = "STATUS_CHANGE"
	}
	if stats.ByType.LocationChange > mostCommonCount {
		mostCommonCount = stats.ByType.LocationChange
		mostCommonType = "LOCATION_CHANGE"
	}
	if stats.ByType.CategoryChange > mostCommonCount {
		mostCommonType = "CATEGORY_CHANGE"
	}
	stats.Summary.MostCommonType = mostCommonType

	// Get earliest and latest creation dates
	var earliestDate, latestDate *time.Time
	if err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Select("MIN(created_at) as earliest, MAX(created_at) as latest").
		Row().Scan(&earliestDate, &latestDate); err != nil {
		return domain.NotificationStatistics{}, domain.ErrInternal(err)
	}

	if earliestDate != nil {
		stats.Summary.EarliestCreationDate = *earliestDate
	}
	if latestDate != nil {
		stats.Summary.LatestCreationDate = *latestDate
	}

	// Calculate average notifications per day
	if earliestDate != nil && latestDate != nil {
		daysDiff := latestDate.Sub(*earliestDate).Hours() / 24
		if daysDiff > 0 {
			stats.Summary.AverageNotificationsPerDay = float64(totalCount) / daysDiff
		}
	}

	return stats, nil
}

// Mark notifications as read/unread (batch update)
func (r *NotificationRepository) MarkNotifications(ctx context.Context, userId string, notificationIds []string, isRead bool) error {
	if len(notificationIds) == 0 {
		return nil
	}

	updates := map[string]interface{}{
		"is_read": isRead,
	}

	if isRead {
		updates["read_at"] = time.Now().UTC()
	} else {
		updates["read_at"] = nil
	}

	err := r.db.WithContext(ctx).Model(&model.Notification{}).
		Where("user_id = ? AND id IN ?", userId, notificationIds).
		Updates(updates).Error
	if err != nil {
		return domain.ErrInternal(err)
	}
	return nil
}
