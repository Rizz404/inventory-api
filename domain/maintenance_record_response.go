package domain

// *==================== Entity Response conversions ====================
func MaintenanceRecordToResponse(d *MaintenanceRecord, langCode string) MaintenanceRecordResponse {
	response := MaintenanceRecordResponse{
		ID:                d.ID,
		ScheduleID:        d.ScheduleID,
		AssetID:           d.AssetID,
		MaintenanceDate:   d.MaintenanceDate,
		CompletionDate:    d.CompletionDate,
		DurationMinutes:   d.DurationMinutes,
		PerformedByUserID: d.PerformedByUser,
		PerformedByVendor: d.PerformedByVendor,
		Result:            d.Result,
		ActualCost:        NewNullableDecimal2(d.ActualCost), // Convert to NullableDecimal2 for 2 decimal places
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
		Translations:      make([]MaintenanceRecordTranslationResponse, len(d.Translations)),
	}

	// Populate Schedule if available
	if d.Schedule != nil {
		scheduleResponse := MaintenanceScheduleToResponse(d.Schedule, langCode)
		response.Schedule = &scheduleResponse
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate User if available
	if d.User != nil {
		userResponse := UserToResponse(d.User)
		response.PerformedByUser = &userResponse
	}

	// Populate translations
	for i, translation := range d.Translations {
		response.Translations[i] = MaintenanceRecordTranslationResponse{
			LangCode: translation.LangCode,
			Title:    translation.Title,
			Notes:    translation.Notes,
		}
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Notes = translation.Notes
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Notes = d.Translations[0].Notes
	}

	return response
}

func MaintenanceRecordToListResponse(d *MaintenanceRecord, langCode string) MaintenanceRecordListResponse {
	response := MaintenanceRecordListResponse{
		ID:                d.ID,
		ScheduleID:        d.ScheduleID,
		AssetID:           d.AssetID,
		MaintenanceDate:   d.MaintenanceDate,
		CompletionDate:    d.CompletionDate,
		DurationMinutes:   d.DurationMinutes,
		PerformedByUserID: d.PerformedByUser,
		PerformedByVendor: d.PerformedByVendor,
		Result:            d.Result,
		ActualCost:        NewNullableDecimal2(d.ActualCost), // Convert to NullableDecimal2 for 2 decimal places
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
	}

	// Populate Schedule if available
	if d.Schedule != nil {
		scheduleResponse := MaintenanceScheduleToListResponse(d.Schedule, langCode)
		response.Schedule = &scheduleResponse
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate User if available
	if d.User != nil {
		userResponse := UserToResponse(d.User)
		response.PerformedByUser = &userResponse
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Notes = translation.Notes
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Notes = d.Translations[0].Notes
	}

	return response
}

func MaintenanceRecordsToResponses(records []MaintenanceRecord, langCode string) []MaintenanceRecordResponse {
	if len(records) == 0 {
		return []MaintenanceRecordResponse{}
	}
	responses := make([]MaintenanceRecordResponse, len(records))
	for i, record := range records {
		responses[i] = MaintenanceRecordToResponse(&record, langCode)
	}
	return responses
}

func MaintenanceRecordsToListResponses(records []MaintenanceRecord, langCode string) []MaintenanceRecordListResponse {
	if len(records) == 0 {
		return []MaintenanceRecordListResponse{}
	}
	responses := make([]MaintenanceRecordListResponse, len(records))
	for i, record := range records {
		responses[i] = MaintenanceRecordToListResponse(&record, langCode)
	}
	return responses
}

func MaintenanceRecordStatisticsToResponse(stats *MaintenanceRecordStatistics) MaintenanceRecordStatisticsResponse {
	resp := MaintenanceRecordStatisticsResponse{
		Total: MaintenanceRecordCountStatisticsResponse{Count: stats.Total.Count},
		CostStatistics: MaintenanceRecordCostStatisticsResponse{
			TotalCost:          NewNullableDecimal2(stats.CostStatistics.TotalCost),
			AverageCost:        NewNullableDecimal2(stats.CostStatistics.AverageCost),
			MinCost:            NewNullableDecimal2(stats.CostStatistics.MinCost),
			MaxCost:            NewNullableDecimal2(stats.CostStatistics.MaxCost),
			RecordsWithCost:    stats.CostStatistics.RecordsWithCost,
			RecordsWithoutCost: stats.CostStatistics.RecordsWithoutCost,
		},
		Summary: MaintenanceRecordSummaryStatisticsResponse{
			TotalRecords:                  stats.Summary.TotalRecords,
			RecordsWithCostInfo:           stats.Summary.RecordsWithCostInfo,
			CostInfoPercentage:            NewDecimal2(stats.Summary.CostInfoPercentage),
			TotalUniqueVendors:            stats.Summary.TotalUniqueVendors,
			TotalUniquePerformers:         stats.Summary.TotalUniquePerformers,
			AverageRecordsPerDay:          NewDecimal2(stats.Summary.AverageRecordsPerDay),
			LatestRecordDate:              stats.Summary.LatestRecordDate,
			EarliestRecordDate:            stats.Summary.EarliestRecordDate,
			MostExpensiveMaintenanceCost:  NewNullableDecimal2(stats.Summary.MostExpensiveMaintenanceCost),
			LeastExpensiveMaintenanceCost: NewNullableDecimal2(stats.Summary.LeastExpensiveMaintenanceCost),
			AssetsWithMaintenance:         stats.Summary.AssetsWithMaintenance,
			AverageMaintenancePerAsset:    NewDecimal2(stats.Summary.AverageMaintenancePerAsset),
		},
	}

	// ByAsset records
	resp.ByAsset = make([]AssetMaintenanceRecordStatisticsResponse, len(stats.ByAsset))
	for i, a := range stats.ByAsset {
		resp.ByAsset[i] = AssetMaintenanceRecordStatisticsResponse{
			AssetID:         a.AssetID,
			AssetName:       a.AssetName,
			AssetTag:        a.AssetTag,
			RecordCount:     a.RecordCount,
			LastMaintenance: a.LastMaintenance,
			TotalCost:       NewDecimal2(a.TotalCost),
			AverageCost:     NewDecimal2(a.AverageCost),
		}
	}

	// ByPerformer
	resp.ByPerformer = make([]UserMaintenanceRecordStatisticsResponse, len(stats.ByPerformer))
	for i, u := range stats.ByPerformer {
		resp.ByPerformer[i] = UserMaintenanceRecordStatisticsResponse{
			UserID:      u.UserID,
			UserName:    u.UserName,
			UserEmail:   u.UserEmail,
			Count:       u.Count,
			TotalCost:   NewDecimal2(u.TotalCost),
			AverageCost: NewDecimal2(u.AverageCost),
		}
	}

	// ByVendor
	resp.ByVendor = make([]VendorMaintenanceRecordStatisticsResponse, len(stats.ByVendor))
	for i, v := range stats.ByVendor {
		resp.ByVendor[i] = VendorMaintenanceRecordStatisticsResponse{
			VendorName:  v.VendorName,
			Count:       v.Count,
			TotalCost:   NewDecimal2(v.TotalCost),
			AverageCost: NewDecimal2(v.AverageCost),
		}
	}

	// Completion trends
	resp.CompletionTrend = make([]MaintenanceRecordCompletionTrendResponse, len(stats.CompletionTrend))
	for i, ct := range stats.CompletionTrend {
		resp.CompletionTrend[i] = MaintenanceRecordCompletionTrendResponse{Date: ct.Date, Count: ct.Count}
	}

	// Monthly trends
	resp.MonthlyTrends = make([]MaintenanceRecordMonthlyTrendResponse, len(stats.MonthlyTrends))
	for i, mt := range stats.MonthlyTrends {
		resp.MonthlyTrends[i] = MaintenanceRecordMonthlyTrendResponse{
			Month:       mt.Month,
			RecordCount: mt.RecordCount,
			TotalCost:   NewDecimal2(mt.TotalCost),
		}
	}

	return resp
}
