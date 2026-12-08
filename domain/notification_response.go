package domain

// *==================== Entity Response conversions ====================
func NotificationToResponse(d *Notification, langCode string) NotificationResponse {
	response := NotificationResponse{
		ID:                d.ID,
		UserID:            d.UserID,
		RelatedEntityType: d.RelatedEntityType,
		RelatedEntityID:   d.RelatedEntityID,
		RelatedAssetID:    d.RelatedAssetID,
		Type:              d.Type,
		Priority:          d.Priority,
		IsRead:            d.IsRead,
		ReadAt:            d.ReadAt,
		ExpiresAt:         d.ExpiresAt,
		CreatedAt:         d.CreatedAt,
		Translations:      make([]NotificationTranslationResponse, len(d.Translations)),
	}

	// Populate translations
	for i, translation := range d.Translations {
		response.Translations[i] = NotificationTranslationResponse{
			LangCode: translation.LangCode,
			Title:    translation.Title,
			Message:  translation.Message,
		}
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Message = translation.Message
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Message = d.Translations[0].Message
	}

	return response
}

func NotificationsToResponses(notifications []Notification, langCode string) []NotificationResponse {
	if len(notifications) == 0 {
		return []NotificationResponse{}
	}
	responses := make([]NotificationResponse, len(notifications))
	for i, notification := range notifications {
		responses[i] = NotificationToResponse(&notification, langCode)
	}
	return responses
}

func NotificationToListResponse(d *Notification, langCode string) NotificationListResponse {
	response := NotificationListResponse{
		ID:                d.ID,
		UserID:            d.UserID,
		RelatedEntityType: d.RelatedEntityType,
		RelatedEntityID:   d.RelatedEntityID,
		RelatedAssetID:    d.RelatedAssetID,
		Type:              d.Type,
		Priority:          d.Priority,
		IsRead:            d.IsRead,
		ReadAt:            d.ReadAt,
		ExpiresAt:         d.ExpiresAt,
		CreatedAt:         d.CreatedAt,
	}

	// Find translation for the requested language
	for _, translation := range d.Translations {
		if translation.LangCode == langCode {
			response.Title = translation.Title
			response.Message = translation.Message
			break
		}
	}

	// If no translation found for requested language, use first available
	if response.Title == "" && len(d.Translations) > 0 {
		response.Title = d.Translations[0].Title
		response.Message = d.Translations[0].Message
	}

	return response
}

func NotificationsToListResponses(notifications []Notification, langCode string) []NotificationListResponse {
	if len(notifications) == 0 {
		return []NotificationListResponse{}
	}
	responses := make([]NotificationListResponse, len(notifications))
	for i, notification := range notifications {
		responses[i] = NotificationToListResponse(&notification, langCode)
	}
	return responses
}

// *==================== Statistics conversions ====================
// NotificationStatisticsToResponse converts NotificationStatistics to NotificationStatisticsResponse
func NotificationStatisticsToResponse(stats *NotificationStatistics) NotificationStatisticsResponse {
	response := NotificationStatisticsResponse{
		Total: NotificationCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		ByType: NotificationTypeStatisticsResponse{
			Maintenance:    stats.ByType.Maintenance,
			Warranty:       stats.ByType.Warranty,
			Issue:          stats.ByType.Issue,
			Movement:       stats.ByType.Movement,
			StatusChange:   stats.ByType.StatusChange,
			LocationChange: stats.ByType.LocationChange,
			CategoryChange: stats.ByType.CategoryChange,
		},
		ByStatus: NotificationStatusStatisticsResponse{
			Read:   stats.ByStatus.Read,
			Unread: stats.ByStatus.Unread,
		},
		Summary: NotificationSummaryStatisticsResponse{
			TotalNotifications:         stats.Summary.TotalNotifications,
			ReadPercentage:             NewDecimal2(stats.Summary.ReadPercentage),
			UnreadPercentage:           NewDecimal2(stats.Summary.UnreadPercentage),
			MostCommonType:             stats.Summary.MostCommonType,
			AverageNotificationsPerDay: NewDecimal2(stats.Summary.AverageNotificationsPerDay),
			LatestCreationDate:         stats.Summary.LatestCreationDate,
			EarliestCreationDate:       stats.Summary.EarliestCreationDate,
		},
	}

	// Convert creation trends
	response.CreationTrends = make([]NotificationCreationTrendResponse, len(stats.CreationTrends))
	for i, trend := range stats.CreationTrends {
		response.CreationTrends[i] = NotificationCreationTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}

	return response
}
