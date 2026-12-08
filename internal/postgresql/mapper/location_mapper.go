package mapper

import (
	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================
func ToModelLocation(d *domain.Location) model.Location {
	modelLocation := model.Location{
		LocationCode: d.LocationCode,
		Building:     d.Building,
		Floor:        d.Floor,
		Latitude:     d.Latitude,
		Longitude:    d.Longitude,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelLocation.ID = model.SQLULID(parsedID)
		}
	}

	return modelLocation
}

func ToModelLocationForCreate(d *domain.Location) model.Location {
	modelLocation := model.Location{
		LocationCode: d.LocationCode,
		Building:     d.Building,
		Floor:        d.Floor,
		Latitude:     d.Latitude,
		Longitude:    d.Longitude,
	}

	return modelLocation
}

func ToModelLocationTranslation(d *domain.LocationTranslation) model.LocationTranslation {
	modelTranslation := model.LocationTranslation{
		LangCode:     d.LangCode,
		LocationName: d.LocationName,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelTranslation.ID = model.SQLULID(parsedID)
		}
	}

	if d.LocationID != "" {
		if parsedLocationID, err := ulid.Parse(d.LocationID); err == nil {
			modelTranslation.LocationID = model.SQLULID(parsedLocationID)
		}
	}

	return modelTranslation
}

func ToModelLocationTranslationForCreate(locationID string, d *domain.LocationTranslation) model.LocationTranslation {
	modelTranslation := model.LocationTranslation{
		LangCode:     d.LangCode,
		LocationName: d.LocationName,
	}

	if locationID != "" {
		if parsedLocationID, err := ulid.Parse(locationID); err == nil {
			modelTranslation.LocationID = model.SQLULID(parsedLocationID)
		}
	}

	return modelTranslation
}

// *==================== Entity conversions ====================
func ToDomainLocation(m *model.Location) domain.Location {
	domainLocation := domain.Location{
		ID:           m.ID.String(),
		LocationCode: m.LocationCode,
		Building:     m.Building,
		Floor:        m.Floor,
		Latitude:     m.Latitude,
		Longitude:    m.Longitude,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}

	if len(m.Translations) > 0 {
		domainLocation.Translations = make([]domain.LocationTranslation, len(m.Translations))
		for i, translation := range m.Translations {
			domainLocation.Translations[i] = ToDomainLocationTranslation(&translation)
		}
	}

	return domainLocation
}

func ToDomainLocations(models []model.Location) []domain.Location {
	if len(models) == 0 {
		return []domain.Location{}
	}
	locations := make([]domain.Location, len(models))
	for i, m := range models {
		locations[i] = ToDomainLocation(&m)
	}
	return locations
}

func ToDomainLocationTranslation(m *model.LocationTranslation) domain.LocationTranslation {
	return domain.LocationTranslation{
		ID:           m.ID.String(),
		LocationID:   m.LocationID.String(),
		LangCode:     m.LangCode,
		LocationName: m.LocationName,
	}
}

// *==================== Update Map conversions (Harus snake case karena untuk database) ====================
func ToModelLocationUpdateMap(payload *domain.UpdateLocationPayload) map[string]any {
	updates := make(map[string]any)

	if payload.LocationCode != nil {
		updates["location_code"] = *payload.LocationCode
	}
	if payload.Building != nil {
		updates["building"] = payload.Building
	}
	if payload.Floor != nil {
		updates["floor"] = payload.Floor
	}
	if payload.Latitude != nil {
		updates["latitude"] = payload.Latitude
	}
	if payload.Longitude != nil {
		updates["longitude"] = payload.Longitude
	}

	return updates
}

func ToModelLocationTranslationUpdateMap(payload *domain.UpdateLocationTranslationPayload) map[string]any {
	updates := make(map[string]any)

	if payload.LocationName != nil {
		updates["location_name"] = *payload.LocationName
	}

	return updates
}

func MapLocationSortFieldToColumn(field domain.LocationSortField) string {
	columnMap := map[domain.LocationSortField]string{
		domain.LocationSortByLocationCode: "location_code",
		domain.LocationSortByLocationName: "lt.location_name",
		domain.LocationSortByBuilding:     "l.building",
		domain.LocationSortByFloor:        "l.floor",
		domain.LocationSortByCreatedAt:    "l.created_at",
		domain.LocationSortByUpdatedAt:    "l.updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "l.created_at"
}
