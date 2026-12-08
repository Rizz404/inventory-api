package domain

// *==================== Entity Response conversions ====================
func ScanLogToResponse(d *ScanLog) ScanLogResponse {
	return ScanLogResponse{
		ID:              d.ID,
		AssetID:         d.AssetID,
		ScannedValue:    d.ScannedValue,
		ScanMethod:      d.ScanMethod,
		ScannedByID:     d.ScannedBy,
		ScanTimestamp:   d.ScanTimestamp,
		ScanLocationLat: d.ScanLocationLat,
		ScanLocationLng: d.ScanLocationLng,
		ScanResult:      d.ScanResult,
	}
}

func ScanLogsToResponses(scanLogs []ScanLog) []ScanLogResponse {
	if len(scanLogs) == 0 {
		return []ScanLogResponse{}
	}
	responses := make([]ScanLogResponse, len(scanLogs))
	for i, scanLog := range scanLogs {
		responses[i] = ScanLogToResponse(&scanLog)
	}
	return responses
}

func ScanLogToListResponse(d *ScanLog) ScanLogListResponse {
	return ScanLogListResponse{
		ID:              d.ID,
		AssetID:         d.AssetID,
		ScannedValue:    d.ScannedValue,
		ScanMethod:      d.ScanMethod,
		ScannedByID:     d.ScannedBy,
		ScanTimestamp:   d.ScanTimestamp,
		ScanLocationLat: d.ScanLocationLat,
		ScanLocationLng: d.ScanLocationLng,
		ScanResult:      d.ScanResult,
	}
}

func ScanLogsToListResponses(scanLogs []ScanLog) []ScanLogListResponse {
	if len(scanLogs) == 0 {
		return []ScanLogListResponse{}
	}
	responses := make([]ScanLogListResponse, len(scanLogs))
	for i, scanLog := range scanLogs {
		responses[i] = ScanLogToListResponse(&scanLog)
	}
	return responses
}

// *==================== Statistics conversions ====================
func ScanLogStatisticsToResponse(stats *ScanLogStatistics) ScanLogStatisticsResponse {
	response := ScanLogStatisticsResponse{
		Total: ScanLogCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		Geographic: ScanGeographicStatisticsResponse{
			WithCoordinates:    stats.Geographic.WithCoordinates,
			WithoutCoordinates: stats.Geographic.WithoutCoordinates,
		},
		Summary: ScanLogSummaryStatisticsResponse{
			TotalScans:            stats.Summary.TotalScans,
			SuccessRate:           NewDecimal2(stats.Summary.SuccessRate),
			ScansWithCoordinates:  stats.Summary.ScansWithCoordinates,
			CoordinatesPercentage: NewDecimal2(stats.Summary.CoordinatesPercentage),
			AverageScansPerDay:    NewDecimal2(stats.Summary.AverageScansPerDay),
			LatestScanDate:        stats.Summary.LatestScanDate,
			EarliestScanDate:      stats.Summary.EarliestScanDate,
		},
	}

	// Convert method statistics
	response.ByMethod = make([]ScanMethodStatisticsResponse, len(stats.ByMethod))
	for i, method := range stats.ByMethod {
		response.ByMethod[i] = ScanMethodStatisticsResponse{
			Method: method.Method,
			Count:  method.Count,
		}
	}

	// Convert result statistics
	response.ByResult = make([]ScanResultStatisticsResponse, len(stats.ByResult))
	for i, result := range stats.ByResult {
		response.ByResult[i] = ScanResultStatisticsResponse{
			Result: result.Result,
			Count:  result.Count,
		}
	}

	// Convert scan trends
	response.ScanTrends = make([]ScanTrendResponse, len(stats.ScanTrends))
	for i, trend := range stats.ScanTrends {
		response.ScanTrends[i] = ScanTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}

	// Convert top scanners
	response.TopScanners = make([]ScannerStatisticsResponse, len(stats.TopScanners))
	for i, scanner := range stats.TopScanners {
		response.TopScanners[i] = ScannerStatisticsResponse{
			UserID: scanner.UserID,
			Count:  scanner.Count,
		}
	}

	return response
}
