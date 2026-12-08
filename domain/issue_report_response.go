package domain

// *==================== Entity Response conversions ====================
func IssueReportToResponse(d *IssueReport, langCode string) IssueReportResponse {
	response := IssueReportResponse{
		ID:           d.ID,
		AssetID:      d.AssetID,
		ReportedByID: d.ReportedBy,
		ReportedDate: d.ReportedDate,
		IssueType:    d.IssueType,
		Priority:     d.Priority,
		Status:       d.Status,
		ResolvedDate: d.ResolvedDate,
		ResolvedByID: d.ResolvedBy,
		CreatedAt:    d.ReportedDate, // Use ReportedDate as CreatedAt since domain doesn't have CreatedAt
		UpdatedAt:    d.ReportedDate, // Use ReportedDate as UpdatedAt since domain doesn't have UpdatedAt
		Translations: make([]IssueReportTranslationResponse, len(d.Translations)),
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate ReportedBy if available
	if d.ReportedByUser != nil {
		response.ReportedBy = UserToResponse(d.ReportedByUser)
	}

	// Populate ResolvedBy if available
	if d.ResolvedByUser != nil {
		userResponse := UserToResponse(d.ResolvedByUser)
		response.ResolvedBy = &userResponse
	}

	// Populate translations
	for i, translation := range d.Translations {
		response.Translations[i] = IssueReportTranslationResponse{
			LangCode:        translation.LangCode,
			Title:           translation.Title,
			Description:     translation.Description,
			ResolutionNotes: translation.ResolutionNotes,
		}
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Description = translation.Description
			response.ResolutionNotes = translation.ResolutionNotes
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Description = d.Translations[0].Description
		response.ResolutionNotes = d.Translations[0].ResolutionNotes
	}

	return response
}

func IssueReportsToResponses(reports []IssueReport, langCode string) []IssueReportResponse {
	if len(reports) == 0 {
		return []IssueReportResponse{}
	}
	responses := make([]IssueReportResponse, len(reports))
	for i, report := range reports {
		responses[i] = IssueReportToResponse(&report, langCode)
	}
	return responses
}

func IssueReportToListResponse(d *IssueReport, langCode string) IssueReportListResponse {
	response := IssueReportListResponse{
		ID:           d.ID,
		AssetID:      d.AssetID,
		ReportedByID: d.ReportedBy,
		ReportedDate: d.ReportedDate,
		IssueType:    d.IssueType,
		Priority:     d.Priority,
		Status:       d.Status,
		ResolvedDate: d.ResolvedDate,
		ResolvedByID: d.ResolvedBy,
		CreatedAt:    d.ReportedDate, // Use ReportedDate as CreatedAt since domain doesn't have CreatedAt
		UpdatedAt:    d.ReportedDate, // Use ReportedDate as UpdatedAt since domain doesn't have UpdatedAt
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate ReportedBy if available
	if d.ReportedByUser != nil {
		response.ReportedBy = UserToResponse(d.ReportedByUser)
	}

	// Populate ResolvedBy if available
	if d.ResolvedByUser != nil {
		userResponse := UserToResponse(d.ResolvedByUser)
		response.ResolvedBy = &userResponse
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Description = translation.Description
			response.ResolutionNotes = translation.ResolutionNotes
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Description = d.Translations[0].Description
		response.ResolutionNotes = d.Translations[0].ResolutionNotes
	}

	return response
}

func IssueReportsToListResponses(reports []IssueReport, langCode string) []IssueReportListResponse {
	if len(reports) == 0 {
		return []IssueReportListResponse{}
	}
	responses := make([]IssueReportListResponse, len(reports))
	for i, report := range reports {
		responses[i] = IssueReportToListResponse(&report, langCode)
	}
	return responses
}

// *==================== Statistics conversions ====================
// IssueReportStatisticsToResponse converts IssueReportStatistics to IssueReportStatisticsResponse
func IssueReportStatisticsToResponse(stats *IssueReportStatistics) IssueReportStatisticsResponse {
	response := IssueReportStatisticsResponse{
		Total: IssueReportCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		ByPriority: IssueReportPriorityStatisticsResponse{
			Low:      stats.ByPriority.Low,
			Medium:   stats.ByPriority.Medium,
			High:     stats.ByPriority.High,
			Critical: stats.ByPriority.Critical,
		},
		ByStatus: IssueReportStatusStatisticsResponse{
			Open:       stats.ByStatus.Open,
			InProgress: stats.ByStatus.InProgress,
			Resolved:   stats.ByStatus.Resolved,
			Closed:     stats.ByStatus.Closed,
		},
		ByType: IssueReportTypeStatisticsResponse{
			Types: stats.ByType.Types,
		},
		Summary: IssueReportSummaryStatisticsResponse{
			TotalReports:            stats.Summary.TotalReports,
			OpenPercentage:          NewDecimal2(stats.Summary.OpenPercentage),
			ResolvedPercentage:      NewDecimal2(stats.Summary.ResolvedPercentage),
			AverageResolutionTime:   NewDecimal2(stats.Summary.AverageResolutionTime),
			MostCommonPriority:      stats.Summary.MostCommonPriority,
			MostCommonType:          stats.Summary.MostCommonType,
			CriticalUnresolvedCount: stats.Summary.CriticalUnresolvedCount,
			AverageReportsPerDay:    NewDecimal2(stats.Summary.AverageReportsPerDay),
			LatestCreationDate:      stats.Summary.LatestCreationDate,
			EarliestCreationDate:    stats.Summary.EarliestCreationDate,
		},
	}

	// Convert creation trends
	response.CreationTrends = make([]IssueReportCreationTrendResponse, len(stats.CreationTrends))
	for i, trend := range stats.CreationTrends {
		response.CreationTrends[i] = IssueReportCreationTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}

	return response
}
