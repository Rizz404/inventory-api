package domain

// *==================== Entity Response conversions ====================
func CategoryToResponse(d *Category, langCode string) CategoryResponse {
	response := CategoryResponse{
		ID:           d.ID,
		ParentID:     d.ParentID,
		CategoryCode: d.CategoryCode,
		ImageURL:     d.ImageURL,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
		Translations: make([]CategoryTranslationResponse, len(d.Translations)),
	}

	// Populate translations
	for i, translation := range d.Translations {
		response.Translations[i] = CategoryTranslationResponse{
			LangCode:     translation.LangCode,
			CategoryName: translation.CategoryName,
			Description:  translation.Description,
		}
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.CategoryName = translation.CategoryName
			response.Description = translation.Description
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.CategoryName == "" && len(d.Translations) > 0 {
		response.CategoryName = d.Translations[0].CategoryName
		response.Description = d.Translations[0].Description
	}

	// Populate parent if exists
	if d.Parent != nil {
		parentResponse := CategoryToResponse(d.Parent, langCode)
		response.Parent = &parentResponse
	}

	return response
}

func CategoriesToResponses(categories []Category, langCode string) []CategoryResponse {
	if len(categories) == 0 {
		return []CategoryResponse{}
	}
	responses := make([]CategoryResponse, len(categories))
	for i, category := range categories {
		responses[i] = CategoryToResponse(&category, langCode)
	}
	return responses
}

func CategoryToListResponse(d *Category, langCode string) CategoryListResponse {
	response := CategoryListResponse{
		ID:           d.ID,
		ParentID:     d.ParentID,
		CategoryCode: d.CategoryCode,
		ImageURL:     d.ImageURL,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.CategoryName = translation.CategoryName
			response.Description = translation.Description
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.CategoryName == "" && len(d.Translations) > 0 {
		response.CategoryName = d.Translations[0].CategoryName
		response.Description = d.Translations[0].Description
	}

	// Populate parent if exists
	if d.Parent != nil {
		parentResponse := CategoryToListResponse(d.Parent, langCode)
		response.Parent = &parentResponse
	}

	return response
}

func CategoriesToListResponses(categories []Category, langCode string) []CategoryListResponse {
	if len(categories) == 0 {
		return []CategoryListResponse{}
	}
	responses := make([]CategoryListResponse, len(categories))
	for i, category := range categories {
		responses[i] = CategoryToListResponse(&category, langCode)
	}
	return responses
}

func CategoryStatisticsToResponse(stats *CategoryStatistics) CategoryStatisticsResponse {
	trends := make([]CategoryCreationTrendResponse, len(stats.CreationTrends))
	for i, trend := range stats.CreationTrends {
		trends[i] = CategoryCreationTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}

	return CategoryStatisticsResponse{
		Total: CategoryCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		ByHierarchy: CategoryHierarchyStatisticsResponse{
			TopLevel:     stats.ByHierarchy.TopLevel,
			WithChildren: stats.ByHierarchy.WithChildren,
			WithParent:   stats.ByHierarchy.WithParent,
		},
		CreationTrends: trends,
		Summary: CategorySummaryStatisticsResponse{
			TotalCategories:                stats.Summary.TotalCategories,
			TopLevelPercentage:             NewDecimal2(stats.Summary.TopLevelPercentage),
			SubCategoriesPercentage:        NewDecimal2(stats.Summary.SubCategoriesPercentage),
			CategoriesWithChildrenCount:    stats.Summary.CategoriesWithChildrenCount,
			CategoriesWithoutChildrenCount: stats.Summary.CategoriesWithoutChildrenCount,
			MaxDepthLevel:                  stats.Summary.MaxDepthLevel,
			AverageCategoriesPerDay:        NewDecimal2(stats.Summary.AverageCategoriesPerDay),
			LatestCreationDate:             stats.Summary.LatestCreationDate,
			EarliestCreationDate:           stats.Summary.EarliestCreationDate,
		},
	}
}
