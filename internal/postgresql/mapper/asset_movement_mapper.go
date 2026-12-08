package mapper

import (
	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================

func ToModelAssetMovement(d *domain.AssetMovement) model.AssetMovement {
	modelMovement := model.AssetMovement{
		MovementDate: d.MovementDate,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelMovement.ID = model.SQLULID(parsedID)
		}
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelMovement.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.FromLocationID != nil && *d.FromLocationID != "" {
		if parsedFromLocationID, err := ulid.Parse(*d.FromLocationID); err == nil {
			modelULID := model.SQLULID(parsedFromLocationID)
			modelMovement.FromLocationID = &modelULID
		}
	}

	if d.ToLocationID != nil && *d.ToLocationID != "" {
		if parsedToLocationID, err := ulid.Parse(*d.ToLocationID); err == nil {
			modelULID := model.SQLULID(parsedToLocationID)
			modelMovement.ToLocationID = &modelULID
		}
	}

	if d.FromUserID != nil && *d.FromUserID != "" {
		if parsedFromUserID, err := ulid.Parse(*d.FromUserID); err == nil {
			modelULID := model.SQLULID(parsedFromUserID)
			modelMovement.FromUserID = &modelULID
		}
	}

	if d.ToUserID != nil && *d.ToUserID != "" {
		if parsedToUserID, err := ulid.Parse(*d.ToUserID); err == nil {
			modelULID := model.SQLULID(parsedToUserID)
			modelMovement.ToUserID = &modelULID
		}
	}

	if d.MovedBy != "" {
		if parsedMovedBy, err := ulid.Parse(d.MovedBy); err == nil {
			modelMovement.MovedBy = model.SQLULID(parsedMovedBy)
		}
	}

	return modelMovement
}

func ToModelAssetMovementForCreate(d *domain.AssetMovement) model.AssetMovement {
	modelMovement := model.AssetMovement{
		MovementDate: d.MovementDate,
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelMovement.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.FromLocationID != nil && *d.FromLocationID != "" {
		if parsedFromLocationID, err := ulid.Parse(*d.FromLocationID); err == nil {
			modelULID := model.SQLULID(parsedFromLocationID)
			modelMovement.FromLocationID = &modelULID
		}
	}

	if d.ToLocationID != nil && *d.ToLocationID != "" {
		if parsedToLocationID, err := ulid.Parse(*d.ToLocationID); err == nil {
			modelULID := model.SQLULID(parsedToLocationID)
			modelMovement.ToLocationID = &modelULID
		}
	}

	if d.FromUserID != nil && *d.FromUserID != "" {
		if parsedFromUserID, err := ulid.Parse(*d.FromUserID); err == nil {
			modelULID := model.SQLULID(parsedFromUserID)
			modelMovement.FromUserID = &modelULID
		}
	}

	if d.ToUserID != nil && *d.ToUserID != "" {
		if parsedToUserID, err := ulid.Parse(*d.ToUserID); err == nil {
			modelULID := model.SQLULID(parsedToUserID)
			modelMovement.ToUserID = &modelULID
		}
	}

	if d.MovedBy != "" {
		if parsedMovedBy, err := ulid.Parse(d.MovedBy); err == nil {
			modelMovement.MovedBy = model.SQLULID(parsedMovedBy)
		}
	}

	return modelMovement
}

func ToModelAssetMovementTranslation(d *domain.AssetMovementTranslation) model.AssetMovementTranslation {
	modelTranslation := model.AssetMovementTranslation{
		LangCode: d.LangCode,
		Notes:    d.Notes,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelTranslation.ID = model.SQLULID(parsedID)
		}
	}

	if d.MovementID != "" {
		if parsedMovementID, err := ulid.Parse(d.MovementID); err == nil {
			modelTranslation.MovementID = model.SQLULID(parsedMovementID)
		}
	}

	return modelTranslation
}

func ToModelAssetMovementTranslationForCreate(movementID string, d *domain.AssetMovementTranslation) model.AssetMovementTranslation {
	modelTranslation := model.AssetMovementTranslation{
		LangCode: d.LangCode,
		Notes:    d.Notes,
	}

	if movementID != "" {
		if parsedMovementID, err := ulid.Parse(movementID); err == nil {
			modelTranslation.MovementID = model.SQLULID(parsedMovementID)
		}
	}

	return modelTranslation
}

func ToModelAssetMovementUpdateMap(payload *domain.UpdateAssetMovementPayload) map[string]interface{} {
	updates := make(map[string]interface{})

	if payload.ToLocationID != nil {
		if *payload.ToLocationID == "" {
			updates["to_location_id"] = nil
		} else {
			if parsedToLocationID, err := ulid.Parse(*payload.ToLocationID); err == nil {
				modelULID := model.SQLULID(parsedToLocationID)
				updates["to_location_id"] = &modelULID
			}
		}
	}

	if payload.ToUserID != nil {
		if *payload.ToUserID == "" {
			updates["to_user_id"] = nil
		} else {
			if parsedToUserID, err := ulid.Parse(*payload.ToUserID); err == nil {
				modelULID := model.SQLULID(parsedToUserID)
				updates["to_user_id"] = &modelULID
			}
		}
	}

	return updates
}

// *==================== Entity conversions ====================
func ToDomainAssetMovement(m *model.AssetMovement) domain.AssetMovement {
	domainMovement := domain.AssetMovement{
		ID:           m.ID.String(),
		AssetID:      m.AssetID.String(),
		MovementDate: m.MovementDate,
		MovedBy:      m.MovedBy.String(),
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}

	if m.FromLocationID != nil && !m.FromLocationID.IsZero() {
		fromLocationIDStr := m.FromLocationID.String()
		domainMovement.FromLocationID = &fromLocationIDStr
	}

	if m.ToLocationID != nil && !m.ToLocationID.IsZero() {
		toLocationIDStr := m.ToLocationID.String()
		domainMovement.ToLocationID = &toLocationIDStr
	}

	if m.FromUserID != nil && !m.FromUserID.IsZero() {
		fromUserIDStr := m.FromUserID.String()
		domainMovement.FromUserID = &fromUserIDStr
	}

	if m.ToUserID != nil && !m.ToUserID.IsZero() {
		toUserIDStr := m.ToUserID.String()
		domainMovement.ToUserID = &toUserIDStr
	}

	if len(m.Translations) > 0 {
		domainMovement.Translations = make([]domain.AssetMovementTranslation, len(m.Translations))
		for i, translation := range m.Translations {
			domainMovement.Translations[i] = ToDomainAssetMovementTranslation(&translation)
		}
	}

	// Populate related entities if preloaded
	if !m.Asset.ID.IsZero() {
		asset := ToDomainAsset(&m.Asset)
		domainMovement.Asset = &asset
	}

	if m.FromLocation != nil && !m.FromLocation.ID.IsZero() {
		location := ToDomainLocation(m.FromLocation)
		domainMovement.FromLocation = &location
	}

	if m.ToLocation != nil && !m.ToLocation.ID.IsZero() {
		location := ToDomainLocation(m.ToLocation)
		domainMovement.ToLocation = &location
	}

	if m.FromUser != nil && !m.FromUser.ID.IsZero() {
		user := ToDomainUser(m.FromUser)
		domainMovement.FromUser = &user
	}

	if m.ToUser != nil && !m.ToUser.ID.IsZero() {
		user := ToDomainUser(m.ToUser)
		domainMovement.ToUser = &user
	}

	if !m.MovedByUser.ID.IsZero() {
		user := ToDomainUser(&m.MovedByUser)
		domainMovement.MovedByUser = &user
	}

	return domainMovement
}

func ToDomainAssetMovements(models []model.AssetMovement) []domain.AssetMovement {
	if len(models) == 0 {
		return []domain.AssetMovement{}
	}
	movements := make([]domain.AssetMovement, len(models))
	for i, m := range models {
		movements[i] = ToDomainAssetMovement(&m)
	}
	return movements
}

func ToDomainAssetMovementTranslation(m *model.AssetMovementTranslation) domain.AssetMovementTranslation {
	return domain.AssetMovementTranslation{
		ID:         m.ID.String(),
		MovementID: m.MovementID.String(),
		LangCode:   m.LangCode,
		Notes:      m.Notes,
	}
}

func MapAssetMovementSortFieldToColumn(field domain.AssetMovementSortField) string {
	columnMap := map[domain.AssetMovementSortField]string{
		domain.AssetMovementSortByMovementDate: "am.movement_date",
		domain.AssetMovementSortByCreatedAt:    "am.created_at",
		domain.AssetMovementSortByUpdatedAt:    "am.updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "am.movement_date"
}
