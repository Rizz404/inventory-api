package domain

// *==================== Entity Response conversions ====================
func AssetToResponse(d *Asset, langCode string) AssetResponse {
	response := AssetResponse{
		ID:                 d.ID,
		AssetTag:           d.AssetTag,
		DataMatrixImageUrl: d.DataMatrixImageUrl,
		AssetName:          d.AssetName,
		CategoryID:         d.CategoryID,
		Brand:              d.Brand,
		Model:              d.Model,
		SerialNumber:       d.SerialNumber,
		PurchaseDate:       d.PurchaseDate,
		PurchasePrice:      NewNullableDecimal2(d.PurchasePrice), // Convert to NullableDecimal2 for 2 decimal places
		VendorName:         d.VendorName,
		WarrantyEnd:        d.WarrantyEnd,
		Status:             d.Status,
		Condition:          d.Condition,
		LocationID:         d.LocationID,
		AssignedToID:       d.AssignedTo,
		CreatedAt:          d.CreatedAt,
		UpdatedAt:          d.UpdatedAt,
	}

	// Populate related entities
	if d.Category != nil {
		categoryResponse := CategoryToResponse(d.Category, langCode)
		response.Category = &categoryResponse
	}

	if d.Location != nil {
		locationResponse := LocationToResponse(d.Location, langCode)
		response.Location = &locationResponse
	}

	if d.User != nil {
		userResponse := UserToResponse(d.User)
		response.AssignedTo = &userResponse
	}

	// Convert images
	if len(d.Images) > 0 {
		response.Images = AssetImagesToResponses(d.Images)
	}

	return response
}

func AssetsToResponses(assets []Asset, langCode string) []AssetResponse {
	if len(assets) == 0 {
		return []AssetResponse{}
	}
	responses := make([]AssetResponse, len(assets))
	for i, asset := range assets {
		responses[i] = AssetToResponse(&asset, langCode)
	}
	return responses
}

func AssetToListResponse(d *Asset, langCode string) AssetListResponse {
	response := AssetListResponse{
		ID:                 d.ID,
		AssetTag:           d.AssetTag,
		DataMatrixImageUrl: d.DataMatrixImageUrl,
		AssetName:          d.AssetName,
		CategoryID:         d.CategoryID,
		Brand:              d.Brand,
		Model:              d.Model,
		SerialNumber:       d.SerialNumber,
		PurchaseDate:       d.PurchaseDate,
		PurchasePrice:      NewNullableDecimal2(d.PurchasePrice), // Convert to NullableDecimal2 for 2 decimal places
		VendorName:         d.VendorName,
		WarrantyEnd:        d.WarrantyEnd,
		Status:             d.Status,
		Condition:          d.Condition,
		LocationID:         d.LocationID,
		AssignedToID:       d.AssignedTo,
		CreatedAt:          d.CreatedAt,
		UpdatedAt:          d.UpdatedAt,
	}

	// Populate related entities
	if d.Category != nil {
		categoryResponse := CategoryToResponse(d.Category, langCode)
		response.Category = &categoryResponse
	}

	if d.Location != nil {
		locationResponse := LocationToResponse(d.Location, langCode)
		response.Location = &locationResponse
	}

	if d.User != nil {
		userResponse := UserToResponse(d.User)
		response.AssignedTo = &userResponse
	}

	return response
}

func AssetsToListResponses(assets []Asset, langCode string) []AssetListResponse {
	responses := make([]AssetListResponse, len(assets))
	for i, asset := range assets {
		responses[i] = AssetToListResponse(&asset, langCode)
	}
	return responses
}

func AssetStatisticsToResponse(stats *AssetStatistics) AssetStatisticsResponse {
	response := AssetStatisticsResponse{
		Total: AssetCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		ByStatus: AssetStatusStatisticsResponse{
			Active:      stats.ByStatus.Active,
			Maintenance: stats.ByStatus.Maintenance,
			Disposed:    stats.ByStatus.Disposed,
			Lost:        stats.ByStatus.Lost,
		},
		ByCondition: AssetConditionStatisticsResponse{
			Good:    stats.ByCondition.Good,
			Fair:    stats.ByCondition.Fair,
			Poor:    stats.ByCondition.Poor,
			Damaged: stats.ByCondition.Damaged,
		},
		ByAssignment: AssetAssignmentStatisticsResponse{
			Assigned:   stats.ByAssignment.Assigned,
			Unassigned: stats.ByAssignment.Unassigned,
		},
		ValueStatistics: AssetValueStatisticsResponse{
			TotalValue:         NewNullableDecimal2(stats.ValueStatistics.TotalValue),
			AverageValue:       NewNullableDecimal2(stats.ValueStatistics.AverageValue),
			MinValue:           NewNullableDecimal2(stats.ValueStatistics.MinValue),
			MaxValue:           NewNullableDecimal2(stats.ValueStatistics.MaxValue),
			AssetsWithValue:    stats.ValueStatistics.AssetsWithValue,
			AssetsWithoutValue: stats.ValueStatistics.AssetsWithoutValue,
		},
		WarrantyStatistics: AssetWarrantyStatisticsResponse{
			ActiveWarranties:  stats.WarrantyStatistics.ActiveWarranties,
			ExpiredWarranties: stats.WarrantyStatistics.ExpiredWarranties,
			NoWarrantyInfo:    stats.WarrantyStatistics.NoWarrantyInfo,
		},
		Summary: AssetSummaryStatisticsResponse{
			TotalAssets:                 stats.Summary.TotalAssets,
			ActiveAssetsPercentage:      NewDecimal2(stats.Summary.ActiveAssetsPercentage),
			MaintenanceAssetsPercentage: NewDecimal2(stats.Summary.MaintenanceAssetsPercentage),
			DisposedAssetsPercentage:    NewDecimal2(stats.Summary.DisposedAssetsPercentage),
			LostAssetsPercentage:        NewDecimal2(stats.Summary.LostAssetsPercentage),
			GoodConditionPercentage:     NewDecimal2(stats.Summary.GoodConditionPercentage),
			FairConditionPercentage:     NewDecimal2(stats.Summary.FairConditionPercentage),
			PoorConditionPercentage:     NewDecimal2(stats.Summary.PoorConditionPercentage),
			DamagedConditionPercentage:  NewDecimal2(stats.Summary.DamagedConditionPercentage),
			AssignedAssetsPercentage:    NewDecimal2(stats.Summary.AssignedAssetsPercentage),
			UnassignedAssetsPercentage:  NewDecimal2(stats.Summary.UnassignedAssetsPercentage),
			AssetsWithPurchasePrice:     stats.Summary.AssetsWithPurchasePrice,
			PurchasePricePercentage:     NewDecimal2(stats.Summary.PurchasePricePercentage),
			AssetsWithDataMatrix:        stats.Summary.AssetsWithDataMatrix,
			DataMatrixPercentage:        NewDecimal2(stats.Summary.DataMatrixPercentage),
			AssetsWithWarranty:          stats.Summary.AssetsWithWarranty,
			WarrantyPercentage:          NewDecimal2(stats.Summary.WarrantyPercentage),
			TotalCategories:             stats.Summary.TotalCategories,
			TotalLocations:              stats.Summary.TotalLocations,
			AverageAssetsPerDay:         NewDecimal2(stats.Summary.AverageAssetsPerDay),
			LatestCreationDate:          stats.Summary.LatestCreationDate,
			EarliestCreationDate:        stats.Summary.EarliestCreationDate,
			MostExpensiveAssetValue:     NewNullableDecimal2(stats.Summary.MostExpensiveAssetValue),
			LeastExpensiveAssetValue:    NewNullableDecimal2(stats.Summary.LeastExpensiveAssetValue),
		},
	}

	// Convert ByCategory slice
	response.ByCategory = make([]AssetByCategoryStatisticsResponse, len(stats.ByCategory))
	for i, category := range stats.ByCategory {
		response.ByCategory[i] = AssetByCategoryStatisticsResponse{
			CategoryID:   category.CategoryID,
			CategoryName: category.CategoryName,
			CategoryCode: category.CategoryCode,
			AssetCount:   category.AssetCount,
			Percentage:   NewDecimal2(category.Percentage),
		}
	}

	// Convert ByLocation slice
	response.ByLocation = make([]AssetByLocationStatisticsResponse, len(stats.ByLocation))
	for i, location := range stats.ByLocation {
		response.ByLocation[i] = AssetByLocationStatisticsResponse{
			LocationID:   location.LocationID,
			LocationName: location.LocationName,
			LocationCode: location.LocationCode,
			AssetCount:   location.AssetCount,
			Percentage:   NewDecimal2(location.Percentage),
		}
	}

	// Convert CreationTrends slice
	response.CreationTrends = make([]AssetCreationTrendResponse, len(stats.CreationTrends))
	for i, trend := range stats.CreationTrends {
		response.CreationTrends[i] = AssetCreationTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}

	return response
}

func ImageToResponse(d *Image) ImageResponse {
	return ImageResponse{
		ID:        d.ID,
		ImageURL:  d.ImageURL,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func AssetImageToResponse(d *AssetImage) AssetImageResponse {
	response := AssetImageResponse{
		ID:           d.ID,
		DisplayOrder: d.DisplayOrder,
		IsPrimary:    d.IsPrimary,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}

	// Get ImageURL from populated Image
	if d.Image != nil {
		response.ImageURL = d.Image.ImageURL
	}

	return response
}

func AssetImagesToResponses(images []AssetImage) []AssetImageResponse {
	if len(images) == 0 {
		return []AssetImageResponse{}
	}
	responses := make([]AssetImageResponse, len(images))
	for i, img := range images {
		responses[i] = AssetImageToResponse(&img)
	}
	return responses
}
