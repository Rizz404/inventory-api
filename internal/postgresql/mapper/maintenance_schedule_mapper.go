package mapper

import (
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================

func ToModelMaintenanceSchedule(d *domain.MaintenanceSchedule) model.MaintenanceSchedule {
	modelSchedule := model.MaintenanceSchedule{
		MaintenanceType:   d.MaintenanceType,
		IsRecurring:       d.IsRecurring,
		IntervalValue:     d.IntervalValue,
		IntervalUnit:      d.IntervalUnit,
		ScheduledTime:     d.ScheduledTime,
		NextScheduledDate: d.NextScheduledDate,
		LastExecutedDate:  d.LastExecutedDate,
		State:             d.State,
		AutoComplete:      d.AutoComplete,
		EstimatedCost:     d.EstimatedCost,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelSchedule.ID = model.SQLULID(parsedID)
		}
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelSchedule.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.CreatedBy != "" {
		if parsedCreatedBy, err := ulid.Parse(d.CreatedBy); err == nil {
			modelSchedule.CreatedBy = model.SQLULID(parsedCreatedBy)
		}
	}

	return modelSchedule
}

func ToModelMaintenanceScheduleForCreate(d *domain.MaintenanceSchedule) model.MaintenanceSchedule {
	modelSchedule := model.MaintenanceSchedule{
		MaintenanceType:   d.MaintenanceType,
		IsRecurring:       d.IsRecurring,
		IntervalValue:     d.IntervalValue,
		IntervalUnit:      d.IntervalUnit,
		ScheduledTime:     d.ScheduledTime,
		NextScheduledDate: d.NextScheduledDate,
		LastExecutedDate:  d.LastExecutedDate,
		State:             d.State,
		AutoComplete:      d.AutoComplete,
		EstimatedCost:     d.EstimatedCost,
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelSchedule.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.CreatedBy != "" {
		if parsedCreatedBy, err := ulid.Parse(d.CreatedBy); err == nil {
			modelSchedule.CreatedBy = model.SQLULID(parsedCreatedBy)
		}
	}

	return modelSchedule
}

func ToModelMaintenanceScheduleTranslation(d *domain.MaintenanceScheduleTranslation) model.MaintenanceScheduleTranslation {
	modelTranslation := model.MaintenanceScheduleTranslation{
		LangCode:    d.LangCode,
		Title:       d.Title,
		Description: d.Description,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelTranslation.ID = model.SQLULID(parsedID)
		}
	}

	if d.ScheduleID != "" {
		if parsedScheduleID, err := ulid.Parse(d.ScheduleID); err == nil {
			modelTranslation.ScheduleID = model.SQLULID(parsedScheduleID)
		}
	}

	return modelTranslation
}

func ToModelMaintenanceScheduleTranslationForCreate(scheduleID string, d *domain.MaintenanceScheduleTranslation) model.MaintenanceScheduleTranslation {
	modelTranslation := model.MaintenanceScheduleTranslation{
		LangCode:    d.LangCode,
		Title:       d.Title,
		Description: d.Description,
	}

	if scheduleID != "" {
		if parsedScheduleID, err := ulid.Parse(scheduleID); err == nil {
			modelTranslation.ScheduleID = model.SQLULID(parsedScheduleID)
		}
	}

	return modelTranslation
}

func ToDomainMaintenanceSchedule(m *model.MaintenanceSchedule) domain.MaintenanceSchedule {
	domainSchedule := domain.MaintenanceSchedule{
		ID:                m.ID.String(),
		AssetID:           m.AssetID.String(),
		MaintenanceType:   m.MaintenanceType,
		IsRecurring:       m.IsRecurring,
		IntervalValue:     m.IntervalValue,
		IntervalUnit:      m.IntervalUnit,
		ScheduledTime:     m.ScheduledTime,
		NextScheduledDate: m.NextScheduledDate,
		LastExecutedDate:  m.LastExecutedDate,
		State:             m.State,
		AutoComplete:      m.AutoComplete,
		EstimatedCost:     m.EstimatedCost,
		CreatedBy:         m.CreatedBy.String(),
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}

	if len(m.Translations) > 0 {
		domainSchedule.Translations = make([]domain.MaintenanceScheduleTranslation, len(m.Translations))
		for i, translation := range m.Translations {
			domainSchedule.Translations[i] = ToDomainMaintenanceScheduleTranslation(&translation)
		}
	}

	// Populate related entities if preloaded
	if !m.Asset.ID.IsZero() {
		asset := ToDomainAsset(&m.Asset)
		domainSchedule.Asset = &asset
	}

	if !m.CreatedByUser.ID.IsZero() {
		user := ToDomainUser(&m.CreatedByUser)
		domainSchedule.CreatedByUser = &user
	}

	return domainSchedule
}

func ToDomainMaintenanceScheduleTranslation(m *model.MaintenanceScheduleTranslation) domain.MaintenanceScheduleTranslation {
	return domain.MaintenanceScheduleTranslation{
		ID:          m.ID.String(),
		ScheduleID:  m.ScheduleID.String(),
		LangCode:    m.LangCode,
		Title:       m.Title,
		Description: m.Description,
	}
}

func ToDomainMaintenanceSchedules(models []model.MaintenanceSchedule) []domain.MaintenanceSchedule {
	if len(models) == 0 {
		return []domain.MaintenanceSchedule{}
	}
	schedules := make([]domain.MaintenanceSchedule, len(models))
	for i, m := range models {
		schedules[i] = ToDomainMaintenanceSchedule(&m)
	}
	return schedules
}

// *==================== Statistics conversions ====================

func MapMaintenanceScheduleSortFieldToColumn(field domain.MaintenanceScheduleSortField) string {
	columnMap := map[domain.MaintenanceScheduleSortField]string{
		domain.MaintenanceScheduleSortByNextScheduledDate: "ms.next_scheduled_date",
		domain.MaintenanceScheduleSortByMaintenanceType:   "ms.maintenance_type",
		domain.MaintenanceScheduleSortByState:             "ms.state",
		domain.MaintenanceScheduleSortByCreatedAt:         "ms.created_at",
		domain.MaintenanceScheduleSortByUpdatedAt:         "ms.updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "ms.next_scheduled_date"
}

// *==================== Update Map conversions (Harus snake case karena untuk database) ====================
func ToModelMaintenanceScheduleUpdateMap(payload *domain.UpdateMaintenanceSchedulePayload) map[string]any {
	updates := make(map[string]any)

	if payload.MaintenanceType != nil {
		if *payload.MaintenanceType == "" {
			updates["maintenance_type"] = nil
		} else {
			updates["maintenance_type"] = *payload.MaintenanceType
		}
	}
	if payload.IsRecurring != nil {
		updates["is_recurring"] = *payload.IsRecurring
	}
	if payload.IntervalValue != nil {
		updates["interval_value"] = *payload.IntervalValue
	}
	if payload.IntervalUnit != nil {
		updates["interval_unit"] = *payload.IntervalUnit
	}
	if payload.ScheduledTime != nil {
		updates["scheduled_time"] = *payload.ScheduledTime
	}
	if payload.NextScheduledDate != nil {
		if *payload.NextScheduledDate == "" {
			updates["next_scheduled_date"] = nil
		} else {
			if parsedDate, err := time.ParseInLocation("2006-01-02", *payload.NextScheduledDate, time.UTC); err == nil {
				updates["next_scheduled_date"] = parsedDate
			}
		}
	}
	if payload.State != nil {
		updates["state"] = *payload.State
	}
	if payload.AutoComplete != nil {
		updates["auto_complete"] = *payload.AutoComplete
	}
	if payload.EstimatedCost != nil {
		updates["estimated_cost"] = *payload.EstimatedCost
	}

	return updates
}
