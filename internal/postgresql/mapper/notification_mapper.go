package mapper

import (
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================

func ToModelNotification(d *domain.Notification) model.Notification {
	modelNotification := model.Notification{
		Type:      d.Type,
		Priority:  d.Priority,
		IsRead:    d.IsRead,
		ReadAt:    d.ReadAt,
		ExpiresAt: d.ExpiresAt,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelNotification.ID = model.SQLULID(parsedID)
		}
	}

	if d.UserID != "" {
		if parsedUserID, err := ulid.Parse(d.UserID); err == nil {
			modelNotification.UserID = model.SQLULID(parsedUserID)
		}
	}

	// Related entity (polymorphic)
	if d.RelatedEntityType != nil {
		modelNotification.RelatedEntityType = d.RelatedEntityType
	}

	if d.RelatedEntityID != nil && *d.RelatedEntityID != "" {
		if parsedEntityID, err := ulid.Parse(*d.RelatedEntityID); err == nil {
			sqlEntityID := model.SQLULID(parsedEntityID)
			modelNotification.RelatedEntityID = &sqlEntityID
		}
	}

	// Legacy support
	if d.RelatedAssetID != nil && *d.RelatedAssetID != "" {
		if parsedAssetID, err := ulid.Parse(*d.RelatedAssetID); err == nil {
			modelULID := model.SQLULID(parsedAssetID)
			modelNotification.RelatedAssetID = &modelULID
		}
	}

	return modelNotification
}

func ToModelNotificationForCreate(d *domain.Notification) model.Notification {
	modelNotification := model.Notification{
		Type:      d.Type,
		Priority:  d.Priority,
		IsRead:    d.IsRead,
		ReadAt:    d.ReadAt,
		ExpiresAt: d.ExpiresAt,
	}

	if d.UserID != "" {
		if parsedUserID, err := ulid.Parse(d.UserID); err == nil {
			modelNotification.UserID = model.SQLULID(parsedUserID)
		}
	}

	// Related entity (polymorphic)
	if d.RelatedEntityType != nil {
		modelNotification.RelatedEntityType = d.RelatedEntityType
	}

	if d.RelatedEntityID != nil && *d.RelatedEntityID != "" {
		if parsedEntityID, err := ulid.Parse(*d.RelatedEntityID); err == nil {
			sqlEntityID := model.SQLULID(parsedEntityID)
			modelNotification.RelatedEntityID = &sqlEntityID
		}
	}

	// Legacy support
	if d.RelatedAssetID != nil && *d.RelatedAssetID != "" {
		if parsedAssetID, err := ulid.Parse(*d.RelatedAssetID); err == nil {
			modelULID := model.SQLULID(parsedAssetID)
			modelNotification.RelatedAssetID = &modelULID
		}
	}

	return modelNotification
}

func ToModelNotificationTranslation(d *domain.NotificationTranslation) model.NotificationTranslation {
	modelTranslation := model.NotificationTranslation{
		LangCode: d.LangCode,
		Title:    d.Title,
		Message:  d.Message,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelTranslation.ID = model.SQLULID(parsedID)
		}
	}

	if d.NotificationID != "" {
		if parsedNotificationID, err := ulid.Parse(d.NotificationID); err == nil {
			modelTranslation.NotificationID = model.SQLULID(parsedNotificationID)
		}
	}

	return modelTranslation
}

func ToModelNotificationTranslationForCreate(notificationID string, d *domain.NotificationTranslation) model.NotificationTranslation {
	modelTranslation := model.NotificationTranslation{
		LangCode: d.LangCode,
		Title:    d.Title,
		Message:  d.Message,
	}

	if notificationID != "" {
		if parsedNotificationID, err := ulid.Parse(notificationID); err == nil {
			modelTranslation.NotificationID = model.SQLULID(parsedNotificationID)
		}
	}

	return modelTranslation
}

// *==================== Entity conversions ====================
func ToDomainNotification(m *model.Notification) domain.Notification {
	domainNotification := domain.Notification{
		ID:        m.ID.String(),
		UserID:    m.UserID.String(),
		Type:      m.Type,
		Priority:  m.Priority,
		IsRead:    m.IsRead,
		ReadAt:    m.ReadAt,
		ExpiresAt: m.ExpiresAt,
		CreatedAt: m.CreatedAt,
	}

	// Related entity (polymorphic)
	if m.RelatedEntityType != nil {
		domainNotification.RelatedEntityType = m.RelatedEntityType
	}

	if m.RelatedEntityID != nil && !m.RelatedEntityID.IsZero() {
		entityIDStr := m.RelatedEntityID.String()
		domainNotification.RelatedEntityID = &entityIDStr
	}

	// Legacy support
	if m.RelatedAssetID != nil && !m.RelatedAssetID.IsZero() {
		assetIDStr := m.RelatedAssetID.String()
		domainNotification.RelatedAssetID = &assetIDStr
	}

	if len(m.Translations) > 0 {
		domainNotification.Translations = make([]domain.NotificationTranslation, len(m.Translations))
		for i, translation := range m.Translations {
			domainNotification.Translations[i] = ToDomainNotificationTranslation(&translation)
		}
	}

	return domainNotification
}

func ToDomainNotificationTranslation(m *model.NotificationTranslation) domain.NotificationTranslation {
	return domain.NotificationTranslation{
		ID:             m.ID.String(),
		NotificationID: m.NotificationID.String(),
		LangCode:       m.LangCode,
		Title:          m.Title,
		Message:        m.Message,
	}
}

func ToDomainNotifications(models []model.Notification) []domain.Notification {
	if len(models) == 0 {
		return []domain.Notification{}
	}
	notifications := make([]domain.Notification, len(models))
	for i, m := range models {
		notifications[i] = ToDomainNotification(&m)
	}
	return notifications
}

// ToModelNotificationUpdateMap converts UpdateNotificationPayload to map for database updates
func ToModelNotificationUpdateMap(payload *domain.UpdateNotificationPayload) map[string]interface{} {
	updates := make(map[string]interface{})

	if payload.IsRead != nil {
		updates["is_read"] = *payload.IsRead
		if *payload.IsRead {
			now := time.Now().UTC()
			updates["read_at"] = now
		} else {
			updates["read_at"] = nil
		}
	}

	if payload.Priority != nil {
		updates["priority"] = *payload.Priority
	}

	if payload.ExpiresAt != nil {
		updates["expires_at"] = *payload.ExpiresAt
	}

	return updates
}

// MapNotificationSortFieldToColumn maps the NotificationSortField to the corresponding database column
func MapNotificationSortFieldToColumn(field domain.NotificationSortField) string {
	columnMap := map[domain.NotificationSortField]string{
		domain.NotificationSortByType:      "n.type",
		domain.NotificationSortByPriority:  "n.priority",
		domain.NotificationSortByTitle:     "nt.title",
		domain.NotificationSortByMessage:   "nt.message",
		domain.NotificationSortByIsRead:    "n.is_read",
		domain.NotificationSortByCreatedAt: "n.created_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "n.created_at"
}
