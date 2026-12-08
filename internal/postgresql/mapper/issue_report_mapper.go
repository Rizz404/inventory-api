package mapper

import (
	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================

func ToModelIssueReport(d *domain.IssueReport) model.IssueReport {
	modelReport := model.IssueReport{
		ReportedDate: d.ReportedDate,
		IssueType:    d.IssueType,
		Priority:     d.Priority,
		Status:       d.Status,
		ResolvedDate: d.ResolvedDate,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelReport.ID = model.SQLULID(parsedID)
		}
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelReport.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.ReportedBy != "" {
		if parsedReportedBy, err := ulid.Parse(d.ReportedBy); err == nil {
			modelReport.ReportedBy = model.SQLULID(parsedReportedBy)
		}
	}

	if d.ResolvedBy != nil && *d.ResolvedBy != "" {
		if parsedResolvedBy, err := ulid.Parse(*d.ResolvedBy); err == nil {
			modelULID := model.SQLULID(parsedResolvedBy)
			modelReport.ResolvedBy = &modelULID
		}
	}

	return modelReport
}

func ToModelIssueReportForCreate(d *domain.IssueReport) model.IssueReport {
	modelReport := model.IssueReport{
		ReportedDate: d.ReportedDate,
		IssueType:    d.IssueType,
		Priority:     d.Priority,
		Status:       d.Status,
		ResolvedDate: d.ResolvedDate,
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelReport.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.ReportedBy != "" {
		if parsedReportedBy, err := ulid.Parse(d.ReportedBy); err == nil {
			modelReport.ReportedBy = model.SQLULID(parsedReportedBy)
		}
	}

	if d.ResolvedBy != nil && *d.ResolvedBy != "" {
		if parsedResolvedBy, err := ulid.Parse(*d.ResolvedBy); err == nil {
			modelULID := model.SQLULID(parsedResolvedBy)
			modelReport.ResolvedBy = &modelULID
		}
	}

	return modelReport
}

func ToModelIssueReportTranslation(d *domain.IssueReportTranslation) model.IssueReportTranslation {
	modelTranslation := model.IssueReportTranslation{
		LangCode:        d.LangCode,
		Title:           d.Title,
		Description:     d.Description,
		ResolutionNotes: d.ResolutionNotes,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelTranslation.ID = model.SQLULID(parsedID)
		}
	}

	if d.ReportID != "" {
		if parsedReportID, err := ulid.Parse(d.ReportID); err == nil {
			modelTranslation.ReportID = model.SQLULID(parsedReportID)
		}
	}

	return modelTranslation
}

func ToModelIssueReportTranslationForCreate(reportID string, d *domain.IssueReportTranslation) model.IssueReportTranslation {
	modelTranslation := model.IssueReportTranslation{
		LangCode:        d.LangCode,
		Title:           d.Title,
		Description:     d.Description,
		ResolutionNotes: d.ResolutionNotes,
	}

	if reportID != "" {
		if parsedReportID, err := ulid.Parse(reportID); err == nil {
			modelTranslation.ReportID = model.SQLULID(parsedReportID)
		}
	}

	return modelTranslation
}

// *==================== Entity conversions ====================
func ToDomainIssueReport(m *model.IssueReport) domain.IssueReport {
	domainReport := domain.IssueReport{
		ID:           m.ID.String(),
		AssetID:      m.AssetID.String(),
		ReportedBy:   m.ReportedBy.String(),
		ReportedDate: m.ReportedDate,
		IssueType:    m.IssueType,
		Priority:     m.Priority,
		Status:       m.Status,
		ResolvedDate: m.ResolvedDate,
	}

	if m.ResolvedBy != nil && !m.ResolvedBy.IsZero() {
		resolvedByStr := m.ResolvedBy.String()
		domainReport.ResolvedBy = &resolvedByStr
	}

	if len(m.Translations) > 0 {
		domainReport.Translations = make([]domain.IssueReportTranslation, len(m.Translations))
		for i, translation := range m.Translations {
			domainReport.Translations[i] = ToDomainIssueReportTranslation(&translation)
		}
	}

	// Populate related entities if preloaded
	if !m.Asset.ID.IsZero() {
		asset := ToDomainAsset(&m.Asset)
		domainReport.Asset = &asset
	}

	if !m.ReportedByUser.ID.IsZero() {
		user := ToDomainUser(&m.ReportedByUser)
		domainReport.ReportedByUser = &user
	}

	if m.ResolvedByUser != nil && !m.ResolvedByUser.ID.IsZero() {
		user := ToDomainUser(m.ResolvedByUser)
		domainReport.ResolvedByUser = &user
	}

	return domainReport
}

func ToDomainIssueReportTranslation(m *model.IssueReportTranslation) domain.IssueReportTranslation {
	return domain.IssueReportTranslation{
		ID:              m.ID.String(),
		ReportID:        m.ReportID.String(),
		LangCode:        m.LangCode,
		Title:           m.Title,
		Description:     m.Description,
		ResolutionNotes: m.ResolutionNotes,
	}
}

func ToDomainIssueReports(models []model.IssueReport) []domain.IssueReport {
	if len(models) == 0 {
		return []domain.IssueReport{}
	}
	reports := make([]domain.IssueReport, len(models))
	for i, m := range models {
		reports[i] = ToDomainIssueReport(&m)
	}
	return reports
}

// ToModelIssueReportUpdateMap converts UpdateIssueReportPayload to map for database updates
func ToModelIssueReportUpdateMap(payload *domain.UpdateIssueReportPayload) map[string]interface{} {
	updates := make(map[string]interface{})

	if payload.Priority != nil {
		updates["priority"] = *payload.Priority
	}

	if payload.Status != nil {
		updates["status"] = *payload.Status
	}

	if payload.ResolvedBy != nil {
		if *payload.ResolvedBy != "" {
			if parsedResolvedBy, err := ulid.Parse(*payload.ResolvedBy); err == nil {
				modelULID := model.SQLULID(parsedResolvedBy)
				updates["resolved_by"] = &modelULID
			}
		} else {
			updates["resolved_by"] = nil
		}
	}

	return updates
}

// ToModelIssueReportTranslationUpdateMap converts UpdateIssueReportTranslationPayload to map for database updates
func ToModelIssueReportTranslationUpdateMap(payload *domain.UpdateIssueReportTranslationPayload) map[string]interface{} {
	updates := make(map[string]interface{})

	if payload.Title != nil {
		updates["title"] = *payload.Title
	}

	if payload.Description != nil {
		updates["description"] = payload.Description
	}

	if payload.ResolutionNotes != nil {
		updates["resolution_notes"] = payload.ResolutionNotes
	}

	return updates
}

func MapIssueReportSortFieldToColumn(field domain.IssueReportSortField) string {
	columnMap := map[domain.IssueReportSortField]string{
		domain.IssueReportSortByReportedDate: "ir.reported_date",
		domain.IssueReportSortByPriority:     "ir.priority",
		domain.IssueReportSortByStatus:       "ir.status",
		domain.IssueReportSortByCreatedAt:    "ir.created_at",
		domain.IssueReportSortByUpdatedAt:    "ir.updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "ir.reported_date"
}
