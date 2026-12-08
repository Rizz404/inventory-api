package domain

// *==================== Entity Response conversions ====================
func LocationToResponse(d *Location, langCode string) LocationResponse {
	response := LocationResponse{
		ID:           d.ID,
		LocationCode: d.LocationCode,
		Building:     d.Building,
		Floor:        d.Floor,
		Latitude:     d.Latitude,
		Longitude:    d.Longitude,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
		Translations: make([]LocationTranslationResponse, len(d.Translations)),
	}

	// Populate translations
	for i, translation := range d.Translations {
		response.Translations[i] = LocationTranslationResponse{
			LangCode:     translation.LangCode,
			LocationName: translation.LocationName,
		}
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.LocationName = translation.LocationName
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.LocationName == "" && len(d.Translations) > 0 {
		response.LocationName = d.Translations[0].LocationName
	}

	return response
}

func LocationsToResponses(locations []Location, langCode string) []LocationResponse {
	responses := make([]LocationResponse, len(locations))
	for i, location := range locations {
		responses[i] = LocationToResponse(&location, langCode)
	}
	return responses
}

func LocationToListResponse(d *Location, langCode string) LocationListResponse {
	response := LocationListResponse{
		ID:           d.ID,
		LocationCode: d.LocationCode,
		Building:     d.Building,
		Floor:        d.Floor,
		Latitude:     d.Latitude,
		Longitude:    d.Longitude,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.LocationName = translation.LocationName
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.LocationName == "" && len(d.Translations) > 0 {
		response.LocationName = d.Translations[0].LocationName
	}

	return response
}

func LocationsToListResponses(locations []Location, langCode string) []LocationListResponse {
	if len(locations) == 0 {
		return []LocationListResponse{}
	}
	responses := make([]LocationListResponse, len(locations))
	for i, location := range locations {
		responses[i] = LocationToListResponse(&location, langCode)
	}
	return responses
}

func LocationStatisticsToResponse(stats *LocationStatistics) LocationStatisticsResponse {
	buildingStats := make([]BuildingStatisticsResponse, len(stats.ByBuilding))
	for i, building := range stats.ByBuilding {
		buildingStats[i] = BuildingStatisticsResponse{
			Building: building.Building,
			Count:    building.Count,
		}
	}

	floorStats := make([]FloorStatisticsResponse, len(stats.ByFloor))
	for i, floor := range stats.ByFloor {
		floorStats[i] = FloorStatisticsResponse{
			Floor: floor.Floor,
			Count: floor.Count,
		}
	}

	trends := make([]LocationCreationTrendResponse, len(stats.CreationTrends))
	for i, trend := range stats.CreationTrends {
		trends[i] = LocationCreationTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}

	return LocationStatisticsResponse{
		Total: LocationCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		ByBuilding: buildingStats,
		ByFloor:    floorStats,
		Geographic: GeographicStatisticsResponse{
			WithCoordinates:    stats.Geographic.WithCoordinates,
			WithoutCoordinates: stats.Geographic.WithoutCoordinates,
			AverageLatitude:    stats.Geographic.AverageLatitude,
			AverageLongitude:   stats.Geographic.AverageLongitude,
		},
		CreationTrends: trends,
		Summary: LocationSummaryStatisticsResponse{
			TotalLocations:           stats.Summary.TotalLocations,
			LocationsWithBuilding:    stats.Summary.LocationsWithBuilding,
			LocationsWithoutBuilding: stats.Summary.LocationsWithoutBuilding,
			LocationsWithFloor:       stats.Summary.LocationsWithFloor,
			LocationsWithoutFloor:    stats.Summary.LocationsWithoutFloor,
			LocationsWithCoordinates: stats.Summary.LocationsWithCoordinates,
			CoordinatesPercentage:    NewDecimal2(stats.Summary.CoordinatesPercentage),
			BuildingPercentage:       NewDecimal2(stats.Summary.BuildingPercentage),
			FloorPercentage:          NewDecimal2(stats.Summary.FloorPercentage),
			TotalBuildings:           stats.Summary.TotalBuildings,
			TotalFloors:              stats.Summary.TotalFloors,
			AverageLocationsPerDay:   NewDecimal2(stats.Summary.AverageLocationsPerDay),
			LatestCreationDate:       stats.Summary.LatestCreationDate,
			EarliestCreationDate:     stats.Summary.EarliestCreationDate,
		},
	}
}
