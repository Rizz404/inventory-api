package mapper

import (
	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================

func ToModelScanLog(d *domain.ScanLog) model.ScanLog {
	modelScanLog := model.ScanLog{
		ScannedValue:    d.ScannedValue,
		ScanMethod:      d.ScanMethod,
		ScanTimestamp:   d.ScanTimestamp,
		ScanLocationLat: d.ScanLocationLat,
		ScanLocationLng: d.ScanLocationLng,
		ScanResult:      d.ScanResult,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelScanLog.ID = model.SQLULID(parsedID)
		}
	}

	if d.AssetID != nil && *d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(*d.AssetID); err == nil {
			modelULID := model.SQLULID(parsedAssetID)
			modelScanLog.AssetID = &modelULID
		}
	}

	if d.ScannedBy != "" {
		if parsedScannedBy, err := ulid.Parse(d.ScannedBy); err == nil {
			modelScanLog.ScannedBy = model.SQLULID(parsedScannedBy)
		}
	}

	return modelScanLog
}

func ToModelScanLogForCreate(d *domain.ScanLog) model.ScanLog {
	modelScanLog := model.ScanLog{
		ScannedValue:    d.ScannedValue,
		ScanMethod:      d.ScanMethod,
		ScanTimestamp:   d.ScanTimestamp,
		ScanLocationLat: d.ScanLocationLat,
		ScanLocationLng: d.ScanLocationLng,
		ScanResult:      d.ScanResult,
	}

	if d.AssetID != nil && *d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(*d.AssetID); err == nil {
			modelULID := model.SQLULID(parsedAssetID)
			modelScanLog.AssetID = &modelULID
		}
	}

	if d.ScannedBy != "" {
		if parsedScannedBy, err := ulid.Parse(d.ScannedBy); err == nil {
			modelScanLog.ScannedBy = model.SQLULID(parsedScannedBy)
		}
	}

	return modelScanLog
}

// *==================== Entity conversions ====================
func ToDomainScanLog(m *model.ScanLog) domain.ScanLog {
	scanLog := domain.ScanLog{
		ID:              m.ID.String(),
		ScannedValue:    m.ScannedValue,
		ScanMethod:      m.ScanMethod,
		ScannedBy:       m.ScannedBy.String(),
		ScanTimestamp:   m.ScanTimestamp,
		ScanLocationLat: m.ScanLocationLat,
		ScanLocationLng: m.ScanLocationLng,
		ScanResult:      m.ScanResult,
	}

	if m.AssetID != nil && !m.AssetID.IsZero() {
		assetIDStr := m.AssetID.String()
		scanLog.AssetID = &assetIDStr
	}

	return scanLog
}

func ToDomainScanLogs(models []model.ScanLog) []domain.ScanLog {
	if len(models) == 0 {
		return []domain.ScanLog{}
	}
	scanLogs := make([]domain.ScanLog, len(models))
	for i, m := range models {
		scanLogs[i] = ToDomainScanLog(&m)
	}
	return scanLogs
}

func MapScanLogSortFieldToColumn(field domain.ScanLogSortField) string {
	columnMap := map[domain.ScanLogSortField]string{
		domain.ScanLogSortByScannedValue:  "scanned_value",
		domain.ScanLogSortByScanMethod:    "scan_method",
		domain.ScanLogSortByScanTimestamp: "scan_timestamp",
		domain.ScanLogSortByScanResult:    "scan_result",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "scan_timestamp"
}
