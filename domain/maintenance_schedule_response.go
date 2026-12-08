package domain

// *==================== Entity Response conversions ====================
func MaintenanceScheduleToResponse(d *MaintenanceSchedule, langCode string) MaintenanceScheduleResponse {
	response := MaintenanceScheduleResponse{
		ID:                d.ID,
		AssetID:           d.AssetID,
		MaintenanceType:   d.MaintenanceType,
		IsRecurring:       d.IsRecurring,
		IntervalValue:     d.IntervalValue,
		IntervalUnit:      d.IntervalUnit,
		ScheduledTime:     d.ScheduledTime,
		NextScheduledDate: d.NextScheduledDate,
		LastExecutedDate:  d.LastExecutedDate,
		State:             d.State,
		AutoComplete:      d.AutoComplete,
		EstimatedCost:     NewNullableDecimal2(d.EstimatedCost),
		CreatedByID:       d.CreatedBy,
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
		Translations:      make([]MaintenanceScheduleTranslationResponse, len(d.Translations)),
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate CreatedBy User if available
	if d.CreatedByUser != nil {
		response.CreatedBy = UserToResponse(d.CreatedByUser)
	}

	// Populate translations
	for i, translation := range d.Translations {
		response.Translations[i] = MaintenanceScheduleTranslationResponse{
			LangCode:    translation.LangCode,
			Title:       translation.Title,
			Description: translation.Description,
		}
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Description = translation.Description
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Description = d.Translations[0].Description
	}

	return response
}

func MaintenanceScheduleToListResponse(d *MaintenanceSchedule, langCode string) MaintenanceScheduleListResponse {
	response := MaintenanceScheduleListResponse{
		ID:                d.ID,
		AssetID:           d.AssetID,
		MaintenanceType:   d.MaintenanceType,
		IsRecurring:       d.IsRecurring,
		IntervalValue:     d.IntervalValue,
		IntervalUnit:      d.IntervalUnit,
		ScheduledTime:     d.ScheduledTime,
		NextScheduledDate: d.NextScheduledDate,
		LastExecutedDate:  d.LastExecutedDate,
		State:             d.State,
		AutoComplete:      d.AutoComplete,
		EstimatedCost:     NewNullableDecimal2(d.EstimatedCost),
		CreatedByID:       d.CreatedBy,
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
	}

	// Populate Asset if available
	if d.Asset != nil {
		response.Asset = AssetToResponse(d.Asset, langCode)
	}

	// Populate CreatedBy User if available
	if d.CreatedByUser != nil {
		response.CreatedBy = UserToResponse(d.CreatedByUser)
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Description = translation.Description
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Description = d.Translations[0].Description
	}

	return response
}

func MaintenanceSchedulesToResponses(schedules []MaintenanceSchedule, langCode string) []MaintenanceScheduleResponse {
	if len(schedules) == 0 {
		return []MaintenanceScheduleResponse{}
	}
	responses := make([]MaintenanceScheduleResponse, len(schedules))
	for i, schedule := range schedules {
		responses[i] = MaintenanceScheduleToResponse(&schedule, langCode)
	}
	return responses
}

func MaintenanceSchedulesToListResponses(schedules []MaintenanceSchedule, langCode string) []MaintenanceScheduleListResponse {
	if len(schedules) == 0 {
		return []MaintenanceScheduleListResponse{}
	}
	responses := make([]MaintenanceScheduleListResponse, len(schedules))
	for i, schedule := range schedules {
		responses[i] = MaintenanceScheduleToListResponse(&schedule, langCode)
	}
	return responses
}

func MaintenanceScheduleStatisticsToResponse(stats *MaintenanceScheduleStatistics) MaintenanceScheduleStatisticsResponse {
	resp := MaintenanceScheduleStatisticsResponse{
		Total: MaintenanceScheduleCountStatisticsResponse{Count: stats.Total.Count},
		ByType: MaintenanceTypeStatisticsResponse{
			Preventive:  stats.ByType.Preventive,
			Corrective:  stats.ByType.Corrective,
			Inspection:  stats.ByType.Inspection,
			Calibration: stats.ByType.Calibration,
		},
		ByStatus: MaintenanceScheduleStatusStatisticsResponse{
			Active:    stats.ByStatus.Active,
			Paused:    stats.ByStatus.Paused,
			Stopped:   stats.ByStatus.Stopped,
			Completed: stats.ByStatus.Completed,
		},
		Summary: MaintenanceScheduleSummaryStatisticsResponse{
			TotalSchedules:                    stats.Summary.TotalSchedules,
			ActiveMaintenancePercentage:       NewDecimal2(stats.Summary.ActiveMaintenancePercentage),
			CompletedMaintenancePercentage:    NewDecimal2(stats.Summary.CompletedMaintenancePercentage),
			PausedMaintenancePercentage:       NewDecimal2(stats.Summary.PausedMaintenancePercentage),
			StoppedMaintenancePercentage:      NewDecimal2(stats.Summary.StoppedMaintenancePercentage),
			PreventiveMaintenancePercentage:   NewDecimal2(stats.Summary.PreventiveMaintenancePercentage),
			CorrectiveMaintenancePercentage:   NewDecimal2(stats.Summary.CorrectiveMaintenancePercentage),
			InspectionMaintenancePercentage:   NewDecimal2(stats.Summary.InspectionMaintenancePercentage),
			CalibrationMaintenancePercentage:  NewDecimal2(stats.Summary.CalibrationMaintenancePercentage),
			AverageScheduleFrequency:          NewDecimal2(stats.Summary.AverageScheduleFrequency),
			UpcomingMaintenanceCount:          stats.Summary.UpcomingMaintenanceCount,
			OverdueMaintenanceCount:           stats.Summary.OverdueMaintenanceCount,
			AssetsWithScheduledMaintenance:    stats.Summary.AssetsWithScheduledMaintenance,
			AssetsWithoutScheduledMaintenance: stats.Summary.AssetsWithoutScheduledMaintenance,
			AverageSchedulesPerDay:            NewDecimal2(stats.Summary.AverageSchedulesPerDay),
			LatestScheduleDate:                stats.Summary.LatestScheduleDate,
			EarliestScheduleDate:              stats.Summary.EarliestScheduleDate,
			TotalUniqueCreators:               stats.Summary.TotalUniqueCreators,
		},
	}

	// ByAsset schedules
	resp.ByAsset = make([]AssetMaintenanceScheduleStatisticsResponse, len(stats.ByAsset))
	for i, a := range stats.ByAsset {
		resp.ByAsset[i] = AssetMaintenanceScheduleStatisticsResponse{
			AssetID:         a.AssetID,
			AssetName:       a.AssetName,
			AssetTag:        a.AssetTag,
			ScheduleCount:   a.ScheduleCount,
			NextMaintenance: a.NextMaintenance,
		}
	}

	// ByCreator
	resp.ByCreator = make([]UserMaintenanceScheduleStatisticsResponse, len(stats.ByCreator))
	for i, u := range stats.ByCreator {
		resp.ByCreator[i] = UserMaintenanceScheduleStatisticsResponse{
			UserID:    u.UserID,
			UserName:  u.UserName,
			UserEmail: u.UserEmail,
			Count:     u.Count,
		}
	}

	// Upcoming & Overdue schedules
	resp.UpcomingSchedule = make([]UpcomingMaintenanceScheduleResponse, len(stats.UpcomingSchedule))
	for i, up := range stats.UpcomingSchedule {
		resp.UpcomingSchedule[i] = UpcomingMaintenanceScheduleResponse{
			ID:                up.ID,
			AssetID:           up.AssetID,
			AssetName:         up.AssetName,
			AssetTag:          up.AssetTag,
			MaintenanceType:   up.MaintenanceType,
			NextScheduledDate: up.NextScheduledDate,
			DaysUntilDue:      up.DaysUntilDue,
			Title:             up.Title,
			Description:       up.Description,
		}
	}

	resp.OverdueSchedule = make([]OverdueMaintenanceScheduleResponse, len(stats.OverdueSchedule))
	for i, od := range stats.OverdueSchedule {
		resp.OverdueSchedule[i] = OverdueMaintenanceScheduleResponse{
			ID:                od.ID,
			AssetID:           od.AssetID,
			AssetName:         od.AssetName,
			AssetTag:          od.AssetTag,
			MaintenanceType:   od.MaintenanceType,
			NextScheduledDate: od.NextScheduledDate,
			DaysOverdue:       od.DaysOverdue,
			Title:             od.Title,
			Description:       od.Description,
		}
	}

	// Frequency trends
	resp.FrequencyTrends = make([]MaintenanceFrequencyTrendResponse, len(stats.FrequencyTrends))
	for i, ft := range stats.FrequencyTrends {
		resp.FrequencyTrends[i] = MaintenanceFrequencyTrendResponse{FrequencyMonths: ft.FrequencyMonths, Count: ft.Count}
	}

	return resp
}
