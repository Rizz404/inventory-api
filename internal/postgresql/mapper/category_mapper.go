package mapper

import (
	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
	"github.com/oklog/ulid/v2"
)

// *==================== Model conversions ====================
func ToModelCategory(d *domain.Category) model.Category {
	modelCategory := model.Category{
		CategoryCode: d.CategoryCode,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelCategory.ID = model.SQLULID(parsedID)
		}
	}

	if d.ParentID != nil && *d.ParentID != "" {
		if parsedID, err := ulid.Parse(*d.ParentID); err == nil {
			modelULID := model.SQLULID(parsedID)
			modelCategory.ParentID = &modelULID
		}
	}

	return modelCategory
}

func ToModelCategoryForCreate(d *domain.Category) model.Category {
	modelCategory := model.Category{
		CategoryCode: d.CategoryCode,
		ImageURL:     d.ImageURL,
	}

	if d.ParentID != nil && *d.ParentID != "" {
		if parsedID, err := ulid.Parse(*d.ParentID); err == nil {
			modelULID := model.SQLULID(parsedID)
			modelCategory.ParentID = &modelULID
		}
	}

	return modelCategory
}

func ToModelCategoryTranslation(d *domain.CategoryTranslation) model.CategoryTranslation {
	modelTranslation := model.CategoryTranslation{
		LangCode:     d.LangCode,
		CategoryName: d.CategoryName,
		Description:  d.Description,
	}

	if d.ID != "" {
		if parsedID, err := ulid.Parse(d.ID); err == nil {
			modelTranslation.ID = model.SQLULID(parsedID)
		}
	}

	if d.CategoryID != "" {
		if parsedCategoryID, err := ulid.Parse(d.CategoryID); err == nil {
			modelTranslation.CategoryID = model.SQLULID(parsedCategoryID)
		}
	}

	return modelTranslation
}

func ToModelCategoryTranslationForCreate(categoryID string, d *domain.CategoryTranslation) model.CategoryTranslation {
	modelTranslation := model.CategoryTranslation{
		LangCode:     d.LangCode,
		CategoryName: d.CategoryName,
		Description:  d.Description,
	}

	if categoryID != "" {
		if parsedCategoryID, err := ulid.Parse(categoryID); err == nil {
			modelTranslation.CategoryID = model.SQLULID(parsedCategoryID)
		}
	}

	return modelTranslation
}

// *==================== Entity conversions ====================
func ToDomainCategory(m *model.Category) domain.Category {
	domainCategory := domain.Category{
		ID:           m.ID.String(),
		CategoryCode: m.CategoryCode,
		ImageURL:     m.ImageURL,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}

	if m.ParentID != nil && !m.ParentID.IsZero() {
		parentIDStr := m.ParentID.String()
		domainCategory.ParentID = &parentIDStr
	}

	if len(m.Translations) > 0 {
		domainCategory.Translations = make([]domain.CategoryTranslation, len(m.Translations))
		for i, translation := range m.Translations {
			domainCategory.Translations[i] = ToDomainCategoryTranslation(&translation)
		}
	}

	if m.Parent != nil {
		parentDomain := ToDomainCategory(m.Parent)
		domainCategory.Parent = &parentDomain
	}

	return domainCategory
}

func ToDomainCategories(models []model.Category) []domain.Category {
	if len(models) == 0 {
		return []domain.Category{}
	}
	categories := make([]domain.Category, len(models))
	for i, m := range models {
		categories[i] = ToDomainCategory(&m)
	}
	return categories
}

func ToDomainCategoryTranslation(m *model.CategoryTranslation) domain.CategoryTranslation {
	return domain.CategoryTranslation{
		ID:           m.ID.String(),
		CategoryID:   m.CategoryID.String(),
		LangCode:     m.LangCode,
		CategoryName: m.CategoryName,
		Description:  m.Description,
	}
}

// *==================== Update Map conversions (Harus snake case karena untuk database) ====================
func ToModelCategoryUpdateMap(payload *domain.UpdateCategoryPayload) map[string]any {
	updates := make(map[string]any)

	// Mengizinkan untuk set ParentID menjadi NULL
	if payload.ParentID != nil {
		if *payload.ParentID == "" {
			updates["parent_id"] = nil
		} else {
			updates["parent_id"] = *payload.ParentID
		}
	}
	if payload.CategoryCode != nil {
		updates["category_code"] = *payload.CategoryCode
	}
	if payload.ImageURL != nil {
		if *payload.ImageURL == "" {
			updates["image_url"] = nil
		} else {
			updates["image_url"] = *payload.ImageURL
		}
	}

	return updates
}

func ToModelCategoryTranslationUpdateMap(payload *domain.UpdateCategoryTranslationPayload) map[string]any {
	updates := make(map[string]any)

	if payload.CategoryName != nil {
		updates["category_name"] = *payload.CategoryName
	}
	if payload.Description != nil {
		updates["description"] = payload.Description
	}

	return updates
}

func MapCategorySortFieldToColumn(field domain.CategorySortField) string {
	columnMap := map[domain.CategorySortField]string{
		domain.CategorySortByCategoryCode: "category_code",
		domain.CategorySortByCategoryName: "ct.category_name",
		domain.CategorySortByCreatedAt:    "c.created_at",
		domain.CategorySortByUpdatedAt:    "c.updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "c.created_at"
}
