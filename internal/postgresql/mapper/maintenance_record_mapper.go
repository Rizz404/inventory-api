package mapper

import (
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================

func ToModelMaintenanceRecord(d *domain.MaintenanceRecord) model.MaintenanceRecord {
	modelRecord := model.MaintenanceRecord{
		MaintenanceDate:   d.MaintenanceDate,
		CompletionDate:    d.CompletionDate,
		DurationMinutes:   d.DurationMinutes,
		PerformedByVendor: d.PerformedByVendor,
		Result:            d.Result,
		ActualCost:        d.ActualCost,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelRecord.ID = model.SQLULID(parsedID)
		}
	}

	if d.ScheduleID != nil && *d.ScheduleID != "" {
		if parsedScheduleID, err := ulid.Parse(*d.ScheduleID); err == nil {
			modelULID := model.SQLULID(parsedScheduleID)
			modelRecord.ScheduleID = &modelULID
		}
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelRecord.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.PerformedByUser != nil && *d.PerformedByUser != "" {
		if parsedPerformedByUser, err := ulid.Parse(*d.PerformedByUser); err == nil {
			modelULID := model.SQLULID(parsedPerformedByUser)
			modelRecord.PerformedByUser = &modelULID
		}
	}

	return modelRecord
}

func ToModelMaintenanceRecordForCreate(d *domain.MaintenanceRecord) model.MaintenanceRecord {
	modelRecord := model.MaintenanceRecord{
		MaintenanceDate:   d.MaintenanceDate,
		CompletionDate:    d.CompletionDate,
		DurationMinutes:   d.DurationMinutes,
		PerformedByVendor: d.PerformedByVendor,
		Result:            d.Result,
		ActualCost:        d.ActualCost,
	}

	if d.ScheduleID != nil && *d.ScheduleID != "" {
		if parsedScheduleID, err := ulid.Parse(*d.ScheduleID); err == nil {
			modelULID := model.SQLULID(parsedScheduleID)
			modelRecord.ScheduleID = &modelULID
		}
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelRecord.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.PerformedByUser != nil && *d.PerformedByUser != "" {
		if parsedPerformedByUser, err := ulid.Parse(*d.PerformedByUser); err == nil {
			modelULID := model.SQLULID(parsedPerformedByUser)
			modelRecord.PerformedByUser = &modelULID
		}
	}

	return modelRecord
}

func ToModelMaintenanceRecordTranslation(d *domain.MaintenanceRecordTranslation) model.MaintenanceRecordTranslation {
	modelTranslation := model.MaintenanceRecordTranslation{
		LangCode: d.LangCode,
		Title:    d.Title,
		Notes:    d.Notes,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelTranslation.ID = model.SQLULID(parsedID)
		}
	}

	if d.RecordID != "" {
		if parsedRecordID, err := ulid.Parse(d.RecordID); err == nil {
			modelTranslation.RecordID = model.SQLULID(parsedRecordID)
		}
	}

	return modelTranslation
}

func ToModelMaintenanceRecordTranslationForCreate(recordID string, d *domain.MaintenanceRecordTranslation) model.MaintenanceRecordTranslation {
	modelTranslation := model.MaintenanceRecordTranslation{
		LangCode: d.LangCode,
		Title:    d.Title,
		Notes:    d.Notes,
	}

	if recordID != "" {
		if parsedRecordID, err := ulid.Parse(recordID); err == nil {
			modelTranslation.RecordID = model.SQLULID(parsedRecordID)
		}
	}

	return modelTranslation
}

func ToDomainMaintenanceRecord(m *model.MaintenanceRecord) domain.MaintenanceRecord {
	domainRecord := domain.MaintenanceRecord{
		ID:                m.ID.String(),
		AssetID:           m.AssetID.String(),
		MaintenanceDate:   m.MaintenanceDate,
		CompletionDate:    m.CompletionDate,
		DurationMinutes:   m.DurationMinutes,
		PerformedByVendor: m.PerformedByVendor,
		Result:            m.Result,
		ActualCost:        m.ActualCost,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}

	if m.ScheduleID != nil && !m.ScheduleID.IsZero() {
		scheduleIDStr := m.ScheduleID.String()
		domainRecord.ScheduleID = &scheduleIDStr
	}

	if m.PerformedByUser != nil && !m.PerformedByUser.IsZero() {
		performedByUserStr := m.PerformedByUser.String()
		domainRecord.PerformedByUser = &performedByUserStr
	}

	// Convert Schedule if preloaded
	if m.Schedule != nil && !m.Schedule.ID.IsZero() {
		schedule := ToDomainMaintenanceSchedule(m.Schedule)
		domainRecord.Schedule = &schedule
	}

	// Convert Asset if preloaded
	if !m.Asset.ID.IsZero() {
		asset := ToDomainAsset(&m.Asset)
		domainRecord.Asset = &asset
	}

	// Convert User if preloaded
	if m.User != nil && !m.User.ID.IsZero() {
		user := ToDomainUser(m.User)
		domainRecord.User = &user
	}

	if len(m.Translations) > 0 {
		domainRecord.Translations = make([]domain.MaintenanceRecordTranslation, len(m.Translations))
		for i, translation := range m.Translations {
			domainRecord.Translations[i] = ToDomainMaintenanceRecordTranslation(&translation)
		}
	}

	return domainRecord
}

func ToDomainMaintenanceRecordTranslation(m *model.MaintenanceRecordTranslation) domain.MaintenanceRecordTranslation {
	return domain.MaintenanceRecordTranslation{
		ID:       m.ID.String(),
		RecordID: m.RecordID.String(),
		LangCode: m.LangCode,
		Title:    m.Title,
		Notes:    m.Notes,
	}
}

func ToDomainMaintenanceRecords(models []model.MaintenanceRecord) []domain.MaintenanceRecord {
	if len(models) == 0 {
		return []domain.MaintenanceRecord{}
	}
	records := make([]domain.MaintenanceRecord, len(models))
	for i, m := range models {
		records[i] = ToDomainMaintenanceRecord(&m)
	}
	return records
}

// *==================== Statistics conversions ====================

func MapMaintenanceRecordSortFieldToColumn(field domain.MaintenanceRecordSortField) string {
	columnMap := map[domain.MaintenanceRecordSortField]string{
		domain.MaintenanceRecordSortByMaintenanceDate: "mr.maintenance_date",
		domain.MaintenanceRecordSortByActualCost:      "mr.actual_cost",
		domain.MaintenanceRecordSortByCreatedAt:       "mr.created_at",
		domain.MaintenanceRecordSortByUpdatedAt:       "mr.updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "mr.created_at"
}

// *==================== Update Map conversions (Harus snake case karena untuk database) ====================
func ToModelMaintenanceRecordUpdateMap(payload *domain.UpdateMaintenanceRecordPayload) map[string]any {
	updates := make(map[string]any)

	if payload.ScheduleID != nil {
		if *payload.ScheduleID == "" {
			updates["schedule_id"] = nil
		} else {
			updates["schedule_id"] = *payload.ScheduleID
		}
	}
	if payload.MaintenanceDate != nil {
		if *payload.MaintenanceDate == "" {
			updates["maintenance_date"] = nil
		} else {
			if parsedDate, err := time.ParseInLocation("2006-01-02", *payload.MaintenanceDate, time.UTC); err == nil {
				updates["maintenance_date"] = parsedDate
			}
		}
	}
	if payload.CompletionDate != nil {
		if payload.CompletionDate == nil {
			updates["completion_date"] = nil
		} else {
			if parsedDate, err := time.ParseInLocation("2006-01-02", *payload.CompletionDate, time.UTC); err == nil {
				updates["completion_date"] = parsedDate
			}
		}
	}
	if payload.DurationMinutes != nil {
		updates["duration_minutes"] = *payload.DurationMinutes
	}
	if payload.PerformedByUser != nil {
		if *payload.PerformedByUser == "" {
			updates["performed_by_user"] = nil
		} else {
			updates["performed_by_user"] = *payload.PerformedByUser
		}
	}
	if payload.PerformedByVendor != nil {
		updates["performed_by_vendor"] = *payload.PerformedByVendor
	}
	if payload.Result != nil {
		updates["result"] = *payload.Result
	}
	if payload.ActualCost != nil {
		updates["actual_cost"] = *payload.ActualCost
	}

	return updates
}
