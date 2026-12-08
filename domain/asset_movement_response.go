package domain

// *==================== Entity Response conversions ====================
func AssetMovementToResponse(d *AssetMovement, langCode string) AssetMovementResponse {
	response := AssetMovementResponse{
		ID:             d.ID,
		AssetID:        d.AssetID,
		FromLocationID: d.FromLocationID,
		ToLocationID:   d.ToLocationID,
		FromUserID:     d.FromUserID,
		ToUserID:       d.ToUserID,
		MovedByID:      d.MovedBy,
		MovementDate:   d.MovementDate,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
		Translations:   make([]AssetMovementTranslationResponse, len(d.Translations)),
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate FromLocation if available
	if d.FromLocation != nil {
		locationResponse := LocationToResponse(d.FromLocation, langCode)
		response.FromLocation = &locationResponse
	}

	// Populate ToLocation if available
	if d.ToLocation != nil {
		locationResponse := LocationToResponse(d.ToLocation, langCode)
		response.ToLocation = &locationResponse
	}

	// Populate FromUser if available
	if d.FromUser != nil {
		userResponse := UserToResponse(d.FromUser)
		response.FromUser = &userResponse
	}

	// Populate ToUser if available
	if d.ToUser != nil {
		userResponse := UserToResponse(d.ToUser)
		response.ToUser = &userResponse
	}

	// Populate MovedBy if available
	if d.MovedByUser != nil {
		response.MovedBy = UserToResponse(d.MovedByUser)
	}

	// Populate translations
	for i, translation := range d.Translations {
		response.Translations[i] = AssetMovementTranslationResponse{
			LangCode: translation.LangCode,
			Notes:    translation.Notes,
		}
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Notes = translation.Notes
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Notes == nil && len(d.Translations) > 0 {
		response.Notes = d.Translations[0].Notes
	}

	return response
}

func AssetMovementsToResponses(movements []AssetMovement, langCode string) []AssetMovementResponse {
	if len(movements) == 0 {
		return []AssetMovementResponse{}
	}
	responses := make([]AssetMovementResponse, len(movements))
	for i, movement := range movements {
		responses[i] = AssetMovementToResponse(&movement, langCode)
	}
	return responses
}

func AssetMovementToListResponse(d *AssetMovement, langCode string) AssetMovementListResponse {
	response := AssetMovementListResponse{
		ID:             d.ID,
		AssetID:        d.AssetID,
		FromLocationID: d.FromLocationID,
		ToLocationID:   d.ToLocationID,
		FromUserID:     d.FromUserID,
		ToUserID:       d.ToUserID,
		MovedByID:      d.MovedBy,
		MovementDate:   d.MovementDate,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate FromLocation if available
	if d.FromLocation != nil {
		locationResponse := LocationToResponse(d.FromLocation, langCode)
		response.FromLocation = &locationResponse
	}

	// Populate ToLocation if available
	if d.ToLocation != nil {
		locationResponse := LocationToResponse(d.ToLocation, langCode)
		response.ToLocation = &locationResponse
	}

	// Populate FromUser if available
	if d.FromUser != nil {
		userResponse := UserToResponse(d.FromUser)
		response.FromUser = &userResponse
	}

	// Populate ToUser if available
	if d.ToUser != nil {
		userResponse := UserToResponse(d.ToUser)
		response.ToUser = &userResponse
	}

	// Populate MovedBy if available
	if d.MovedByUser != nil {
		response.MovedBy = UserToResponse(d.MovedByUser)
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Notes = translation.Notes
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Notes == nil && len(d.Translations) > 0 {
		response.Notes = d.Translations[0].Notes
	}

	return response
}

func AssetMovementsToListResponses(movements []AssetMovement, langCode string) []AssetMovementListResponse {
	if len(movements) == 0 {
		return []AssetMovementListResponse{}
	}
	responses := make([]AssetMovementListResponse, len(movements))
	for i, movement := range movements {
		responses[i] = AssetMovementToListResponse(&movement, langCode)
	}
	return responses
}

// *==================== Statistics conversions ====================
func AssetMovementStatisticsToResponse(stats *AssetMovementStatistics) AssetMovementStatisticsResponse {
	return AssetMovementStatisticsResponse{
		Total: AssetMovementCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		ByAsset:         AssetMovementByAssetStatsToResponses(stats.ByAsset),
		ByLocation:      AssetMovementByLocationStatsToResponses(stats.ByLocation),
		ByUser:          AssetMovementByUserStatsToResponses(stats.ByUser),
		ByMovementType:  AssetMovementTypeStatisticsToResponse(stats.ByMovementType),
		RecentMovements: AssetMovementRecentStatsToResponses(stats.RecentMovements),
		MovementTrends:  AssetMovementTrendsToResponses(stats.MovementTrends),
		Summary:         AssetMovementSummaryStatisticsToResponse(stats.Summary),
	}
}

func AssetMovementByAssetStatsToResponses(stats []AssetMovementByAssetStats) []AssetMovementByAssetStatsResponse {
	responses := make([]AssetMovementByAssetStatsResponse, len(stats))
	for i, stat := range stats {
		responses[i] = AssetMovementByAssetStatsResponse{
			AssetID:       stat.AssetID,
			AssetTag:      stat.AssetTag,
			AssetName:     stat.AssetName,
			MovementCount: stat.MovementCount,
		}
	}
	return responses
}

func AssetMovementByLocationStatsToResponses(stats []AssetMovementByLocationStats) []AssetMovementByLocationStatsResponse {
	responses := make([]AssetMovementByLocationStatsResponse, len(stats))
	for i, stat := range stats {
		responses[i] = AssetMovementByLocationStatsResponse{
			LocationID:    stat.LocationID,
			LocationCode:  stat.LocationCode,
			LocationName:  stat.LocationName,
			IncomingCount: stat.IncomingCount,
			OutgoingCount: stat.OutgoingCount,
			NetMovement:   stat.NetMovement,
		}
	}
	return responses
}

func AssetMovementByUserStatsToResponses(stats []AssetMovementByUserStats) []AssetMovementByUserStatsResponse {
	responses := make([]AssetMovementByUserStatsResponse, len(stats))
	for i, stat := range stats {
		responses[i] = AssetMovementByUserStatsResponse{
			UserID:        stat.UserID,
			UserName:      stat.UserName,
			MovementCount: stat.MovementCount,
		}
	}
	return responses
}

func AssetMovementTypeStatisticsToResponse(stats AssetMovementTypeStatistics) AssetMovementTypeStatisticsResponse {
	return AssetMovementTypeStatisticsResponse{
		LocationToLocation: stats.LocationToLocation,
		LocationToUser:     stats.LocationToUser,
		UserToLocation:     stats.UserToLocation,
		UserToUser:         stats.UserToUser,
		NewAsset:           stats.NewAsset,
	}
}

func AssetMovementRecentStatsToResponses(stats []AssetMovementRecentStats) []AssetMovementRecentStatsResponse {
	responses := make([]AssetMovementRecentStatsResponse, len(stats))
	for i, stat := range stats {
		responses[i] = AssetMovementRecentStatsResponse{
			ID:           stat.ID,
			AssetTag:     stat.AssetTag,
			AssetName:    stat.AssetName,
			FromLocation: stat.FromLocation,
			ToLocation:   stat.ToLocation,
			FromUser:     stat.FromUser,
			ToUser:       stat.ToUser,
			MovedBy:      stat.MovedBy,
			MovementDate: stat.MovementDate,
			MovementType: stat.MovementType,
		}
	}
	return responses
}

func AssetMovementTrendsToResponses(trends []AssetMovementTrend) []AssetMovementTrendResponse {
	responses := make([]AssetMovementTrendResponse, len(trends))
	for i, trend := range trends {
		responses[i] = AssetMovementTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}
	return responses
}

func AssetMovementSummaryStatisticsToResponse(summary AssetMovementSummaryStatistics) AssetMovementSummaryStatisticsResponse {
	return AssetMovementSummaryStatisticsResponse{
		TotalMovements:            summary.TotalMovements,
		MovementsToday:            summary.MovementsToday,
		MovementsThisWeek:         summary.MovementsThisWeek,
		MovementsThisMonth:        summary.MovementsThisMonth,
		MostActiveAsset:           summary.MostActiveAsset,
		MostActiveLocation:        summary.MostActiveLocation,
		MostActiveUser:            summary.MostActiveUser,
		AverageMovementsPerDay:    NewDecimal2(summary.AverageMovementsPerDay),
		AverageMovementsPerAsset:  NewDecimal2(summary.AverageMovementsPerAsset),
		LatestMovementDate:        summary.LatestMovementDate,
		EarliestMovementDate:      summary.EarliestMovementDate,
		UniqueAssetsWithMovements: summary.UniqueAssetsWithMovements,
		UniqueLocationsInvolved:   summary.UniqueLocationsInvolved,
		UniqueUsersInvolved:       summary.UniqueUsersInvolved,
	}
}
