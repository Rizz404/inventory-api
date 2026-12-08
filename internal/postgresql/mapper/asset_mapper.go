package mapper

import (
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================
func ToModelAsset(d *domain.Asset) model.Asset {
	modelAsset := model.Asset{
		AssetTag:           d.AssetTag,
		DataMatrixImageUrl: d.DataMatrixImageUrl,
		AssetName:          d.AssetName,
		Brand:              d.Brand,
		Model:              d.Model,
		SerialNumber:       d.SerialNumber,
		PurchaseDate:       d.PurchaseDate,
		PurchasePrice:      d.PurchasePrice,
		VendorName:         d.VendorName,
		WarrantyEnd:        d.WarrantyEnd,
		Status:             d.Status,
		Condition:          d.Condition,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelAsset.ID = model.SQLULID(parsedID)
		}
	}

	if d.CategoryID != "" {
		if parsedCategoryID, err := ulid.Parse(d.CategoryID); err == nil {
			modelAsset.CategoryID = model.SQLULID(parsedCategoryID)
		}
	}

	if d.LocationID != nil && *d.LocationID != "" {
		if parsedLocationID, err := ulid.Parse(*d.LocationID); err == nil {
			modelULID := model.SQLULID(parsedLocationID)
			modelAsset.LocationID = &modelULID
		}
	}

	if d.AssignedTo != nil && *d.AssignedTo != "" {
		if parsedAssignedTo, err := ulid.Parse(*d.AssignedTo); err == nil {
			modelULID := model.SQLULID(parsedAssignedTo)
			modelAsset.AssignedTo = &modelULID
		}
	}

	return modelAsset
}

func ToModelAssetForCreate(d *domain.Asset) model.Asset {
	modelAsset := model.Asset{
		AssetTag:           d.AssetTag,
		DataMatrixImageUrl: d.DataMatrixImageUrl,
		AssetName:          d.AssetName,
		Brand:              d.Brand,
		Model:              d.Model,
		SerialNumber:       d.SerialNumber,
		PurchaseDate:       d.PurchaseDate,
		PurchasePrice:      d.PurchasePrice,
		VendorName:         d.VendorName,
		WarrantyEnd:        d.WarrantyEnd,
		Status:             d.Status,
		Condition:          d.Condition,
	}

	if d.CategoryID != "" {
		if parsedCategoryID, err := ulid.Parse(d.CategoryID); err == nil {
			modelAsset.CategoryID = model.SQLULID(parsedCategoryID)
		}
	}

	if d.LocationID != nil && *d.LocationID != "" {
		if parsedLocationID, err := ulid.Parse(*d.LocationID); err == nil {
			modelULID := model.SQLULID(parsedLocationID)
			modelAsset.LocationID = &modelULID
		}
	}

	if d.AssignedTo != nil && *d.AssignedTo != "" {
		if parsedAssignedTo, err := ulid.Parse(*d.AssignedTo); err == nil {
			modelULID := model.SQLULID(parsedAssignedTo)
			modelAsset.AssignedTo = &modelULID
		}
	}

	return modelAsset
}

// *==================== Entity conversions ====================
func ToDomainAsset(m *model.Asset) domain.Asset {
	domainAsset := domain.Asset{
		ID:                 m.ID.String(),
		AssetTag:           m.AssetTag,
		DataMatrixImageUrl: m.DataMatrixImageUrl,
		AssetName:          m.AssetName,
		CategoryID:         m.CategoryID.String(),
		Brand:              m.Brand,
		Model:              m.Model,
		SerialNumber:       m.SerialNumber,
		PurchaseDate:       m.PurchaseDate,
		PurchasePrice:      m.PurchasePrice,
		VendorName:         m.VendorName,
		WarrantyEnd:        m.WarrantyEnd,
		Status:             m.Status,
		Condition:          m.Condition,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}

	if m.LocationID != nil && !m.LocationID.IsZero() {
		locationIDStr := m.LocationID.String()
		domainAsset.LocationID = &locationIDStr
	}

	if m.AssignedTo != nil && !m.AssignedTo.IsZero() {
		assignedToStr := m.AssignedTo.String()
		domainAsset.AssignedTo = &assignedToStr
	}

	// Populate related entities if preloaded
	if !m.Category.ID.IsZero() {
		category := ToDomainCategory(&m.Category)
		domainAsset.Category = &category
	}

	if m.Location != nil && !m.Location.ID.IsZero() {
		location := ToDomainLocation(m.Location)
		domainAsset.Location = &location
	}

	if m.User != nil && !m.User.ID.IsZero() {
		user := ToDomainUser(m.User)
		domainAsset.User = &user
	}

	// Convert images if preloaded
	if len(m.AssetImages) > 0 {
		domainAsset.Images = ToDomainAssetImages(m.AssetImages)
	}

	return domainAsset
}

func ToDomainAssets(models []model.Asset) []domain.Asset {
	if len(models) == 0 {
		return []domain.Asset{}
	}
	assets := make([]domain.Asset, len(models))
	for i, m := range models {
		assets[i] = ToDomainAsset(&m)
	}
	return assets
}

// *==================== Update Map conversions (Harus snake case karena untuk database) ====================
func ToModelAssetUpdateMap(payload *domain.UpdateAssetPayload) map[string]any {
	updates := make(map[string]any)

	if payload.AssetTag != nil {
		updates["asset_tag"] = *payload.AssetTag
	}
	if payload.DataMatrixImageUrl != nil {
		updates["data_matrix_image_url"] = *payload.DataMatrixImageUrl
	}
	if payload.AssetName != nil {
		updates["asset_name"] = *payload.AssetName
	}
	if payload.CategoryID != nil {
		updates["category_id"] = *payload.CategoryID
	}
	if payload.Brand != nil {
		updates["brand"] = payload.Brand
	}
	if payload.Model != nil {
		updates["model"] = payload.Model
	}
	if payload.SerialNumber != nil {
		updates["serial_number"] = payload.SerialNumber
	}
	if payload.PurchaseDate != nil {
		if *payload.PurchaseDate == "" {
			updates["purchase_date"] = nil
		} else {
			if parsedDate, err := time.ParseInLocation("2006-01-02", *payload.PurchaseDate, time.UTC); err == nil {
				updates["purchase_date"] = parsedDate
			}
		}
	}
	if payload.PurchasePrice != nil {
		updates["purchase_price"] = payload.PurchasePrice
	}
	if payload.VendorName != nil {
		updates["vendor_name"] = payload.VendorName
	}
	if payload.WarrantyEnd != nil {
		if *payload.WarrantyEnd == "" {
			updates["warranty_end"] = nil
		} else {
			if parsedDate, err := time.ParseInLocation("2006-01-02", *payload.WarrantyEnd, time.UTC); err == nil {
				updates["warranty_end"] = parsedDate
			}
		}
	}
	if payload.Status != nil {
		updates["status"] = *payload.Status
	}
	if payload.Condition != nil {
		updates["condition_status"] = *payload.Condition
	}
	if payload.LocationID != nil {
		if *payload.LocationID == "" {
			updates["location_id"] = nil
		} else {
			updates["location_id"] = *payload.LocationID
		}
	}
	if payload.AssignedTo != nil {
		if *payload.AssignedTo == "" {
			updates["assigned_to"] = nil
		} else {
			updates["assigned_to"] = *payload.AssignedTo
		}
	}

	return updates
}

func MapAssetSortFieldToColumn(field domain.AssetSortField) string {
	columnMap := map[domain.AssetSortField]string{
		domain.AssetSortByAssetTag:      "asset_tag",
		domain.AssetSortByAssetName:     "asset_name",
		domain.AssetSortByBrand:         "brand",
		domain.AssetSortByModel:         "model",
		domain.AssetSortBySerialNumber:  "serial_number",
		domain.AssetSortByPurchaseDate:  "purchase_date",
		domain.AssetSortByPurchasePrice: "purchase_price",
		domain.AssetSortByVendorName:    "vendor_name",
		domain.AssetSortByWarrantyEnd:   "warranty_end",
		domain.AssetSortByStatus:        "status",
		domain.AssetSortByCondition:     "condition_status",
		domain.AssetSortByCreatedAt:     "created_at",
		domain.AssetSortByUpdatedAt:     "updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "created_at"
}

// *==================== Asset Image conversions ====================

// Image mappers
func ToModelImage(d *domain.Image) model.Image {
	modelImage := model.Image{
		ImageURL: d.ImageURL,
		PublicID: d.PublicID,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelImage.ID = model.SQLULID(parsedID)
		}
	}

	return modelImage
}

func ToModelImageForCreate(d *domain.Image) model.Image {
	return model.Image{
		ImageURL: d.ImageURL,
		PublicID: d.PublicID,
	}
}

func ToDomainImage(m *model.Image) domain.Image {
	return domain.Image{
		ID:        m.ID.String(),
		ImageURL:  m.ImageURL,
		PublicID:  m.PublicID,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func ToDomainImages(models []model.Image) []domain.Image {
	if len(models) == 0 {
		return []domain.Image{}
	}
	images := make([]domain.Image, len(models))
	for i, m := range models {
		images[i] = ToDomainImage(&m)
	}
	return images
}

// AssetImage junction mappers
func ToModelAssetImage(d *domain.AssetImage) model.AssetImage {
	modelImage := model.AssetImage{
		DisplayOrder: d.DisplayOrder,
		IsPrimary:    d.IsPrimary,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelImage.ID = model.SQLULID(parsedID)
		}
	}

	if d.AssetID != "" {
		if parsedAssetID, err := ulid.Parse(d.AssetID); err == nil {
			modelImage.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if d.ImageID != "" {
		if parsedImageID, err := ulid.Parse(d.ImageID); err == nil {
			modelImage.ImageID = model.SQLULID(parsedImageID)
		}
	}

	return modelImage
}

func ToModelAssetImageForCreate(assetID string, imageID string, displayOrder int, isPrimary bool) model.AssetImage {
	modelImage := model.AssetImage{
		DisplayOrder: displayOrder,
		IsPrimary:    isPrimary,
	}

	if assetID != "" {
		if parsedAssetID, err := ulid.Parse(assetID); err == nil {
			modelImage.AssetID = model.SQLULID(parsedAssetID)
		}
	}

	if imageID != "" {
		if parsedImageID, err := ulid.Parse(imageID); err == nil {
			modelImage.ImageID = model.SQLULID(parsedImageID)
		}
	}

	return modelImage
}

func ToDomainAssetImage(m *model.AssetImage) domain.AssetImage {
	domainAssetImage := domain.AssetImage{
		ID:           m.ID.String(),
		AssetID:      m.AssetID.String(),
		ImageID:      m.ImageID.String(),
		DisplayOrder: m.DisplayOrder,
		IsPrimary:    m.IsPrimary,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}

	// Populate image if preloaded
	if m.Image != nil && !m.Image.ID.IsZero() {
		image := ToDomainImage(m.Image)
		domainAssetImage.Image = &image
	}

	return domainAssetImage
}

func ToDomainAssetImages(models []model.AssetImage) []domain.AssetImage {
	if len(models) == 0 {
		return []domain.AssetImage{}
	}
	images := make([]domain.AssetImage, len(models))
	for i, m := range models {
		images[i] = ToDomainAssetImage(&m)
	}
	return images
}
