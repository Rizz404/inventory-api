package domain

// *==================== Entity Response conversions ====================
func UserToResponse(u *User) UserResponse {
	return UserResponse{
		ID:            u.ID,
		Name:          u.Name,
		Email:         u.Email,
		FullName:      u.FullName,
		Role:          u.Role,
		EmployeeID:    u.EmployeeID,
		PreferredLang: u.PreferredLang,
		IsActive:      u.IsActive,
		AvatarURL:     u.AvatarURL,
		PhoneNumber:   u.PhoneNumber,
		FCMToken:      u.FCMToken,
		LastLogin:     u.LastLogin,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}

func UsersToResponses(users []User) []UserResponse {
	if len(users) == 0 {
		return []UserResponse{}
	}
	responses := make([]UserResponse, len(users))
	for i, user := range users {
		responses[i] = UserToResponse(&user)
	}
	return responses
}

func UserToListResponse(u *User) UserListResponse {
	return UserListResponse{
		ID:            u.ID,
		Name:          u.Name,
		Email:         u.Email,
		FullName:      u.FullName,
		Role:          u.Role,
		EmployeeID:    u.EmployeeID,
		PreferredLang: u.PreferredLang,
		IsActive:      u.IsActive,
		AvatarURL:     u.AvatarURL,
		PhoneNumber:   u.PhoneNumber,
		LastLogin:     u.LastLogin,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}

func UsersToListResponses(users []User) []UserListResponse {
	if len(users) == 0 {
		return []UserListResponse{}
	}
	responses := make([]UserListResponse, len(users))
	for i, user := range users {
		responses[i] = UserToListResponse(&user)
	}
	return responses
}

// *==================== Statistics conversions ====================
func StatisticsToResponse(stats *UserStatistics) UserStatisticsResponse {
	trends := make([]RegistrationTrendResponse, len(stats.RegistrationTrends))
	for i, trend := range stats.RegistrationTrends {
		trends[i] = RegistrationTrendResponse{
			Date:  trend.Date,
			Count: trend.Count,
		}
	}

	return UserStatisticsResponse{
		Total: UserCountStatisticsResponse{
			Count: stats.Total.Count,
		},
		ByStatus: UserStatusStatisticsResponse{
			Active:   stats.ByStatus.Active,
			Inactive: stats.ByStatus.Inactive,
		},
		ByRole: UserRoleStatisticsResponse{
			Admin:    stats.ByRole.Admin,
			Staff:    stats.ByRole.Staff,
			Employee: stats.ByRole.Employee,
		},
		RegistrationTrends: trends,
		Summary: UserSummaryStatisticsResponse{
			TotalUsers:               stats.Summary.TotalUsers,
			ActiveUsersPercentage:    NewDecimal2(stats.Summary.ActiveUsersPercentage),
			InactiveUsersPercentage:  NewDecimal2(stats.Summary.InactiveUsersPercentage),
			AdminPercentage:          NewDecimal2(stats.Summary.AdminPercentage),
			StaffPercentage:          NewDecimal2(stats.Summary.StaffPercentage),
			EmployeePercentage:       NewDecimal2(stats.Summary.EmployeePercentage),
			AverageUsersPerDay:       NewDecimal2(stats.Summary.AverageUsersPerDay),
			LatestRegistrationDate:   stats.Summary.LatestRegistrationDate,
			EarliestRegistrationDate: stats.Summary.EarliestRegistrationDate,
		},
	}
}

func PersonalStatisticsToResponse(stats *UserPersonalStatistics) UserPersonalStatisticsResponse {
	// Convert asset items
	assetItems := make([]UserPersonalAssetItemResponse, len(stats.Assets.Items))
	for i, item := range stats.Assets.Items {
		assetItems[i] = UserPersonalAssetItemResponse{
			AssetID:      item.AssetID,
			AssetTag:     item.AssetTag,
			Name:         item.Name,
			Category:     item.Category,
			Condition:    item.Condition,
			Value:        NewDecimal2(item.Value),
			AssignedDate: item.AssignedDate,
		}
	}

	// Convert issue report items
	issueItems := make([]UserPersonalIssueReportItemResponse, len(stats.IssueReports.RecentIssues))
	for i, item := range stats.IssueReports.RecentIssues {
		issueItems[i] = UserPersonalIssueReportItemResponse{
			IssueID:      item.IssueID,
			AssetID:      item.AssetID,
			AssetTag:     item.AssetTag,
			Title:        item.Title,
			Priority:     item.Priority,
			Status:       item.Status,
			ReportedDate: item.ReportedDate,
		}
	}

	return UserPersonalStatisticsResponse{
		UserID:   stats.UserID,
		UserName: stats.UserName,
		Role:     stats.Role,
		Assets: UserPersonalAssetStatisticsResponse{
			Total: UserPersonalAssetTotalStatisticsResponse{
				Count:      stats.Assets.Total.Count,
				TotalValue: NewDecimal2(stats.Assets.Total.TotalValue),
			},
			ByCondition: UserPersonalAssetConditionStatisticsResponse{
				Good:    stats.Assets.ByCondition.Good,
				Fair:    stats.Assets.ByCondition.Fair,
				Poor:    stats.Assets.ByCondition.Poor,
				Damaged: stats.Assets.ByCondition.Damaged,
			},
			Items: assetItems,
		},
		IssueReports: UserPersonalIssueReportStatisticsResponse{
			Total: UserPersonalIssueReportTotalStatisticsResponse{
				Count: stats.IssueReports.Total.Count,
			},
			ByStatus: UserPersonalIssueReportStatusStatisticsResponse{
				Open:       stats.IssueReports.ByStatus.Open,
				InProgress: stats.IssueReports.ByStatus.InProgress,
				Resolved:   stats.IssueReports.ByStatus.Resolved,
				Closed:     stats.IssueReports.ByStatus.Closed,
			},
			ByPriority: UserPersonalIssueReportPriorityStatisticsResponse{
				High:   stats.IssueReports.ByPriority.High,
				Medium: stats.IssueReports.ByPriority.Medium,
				Low:    stats.IssueReports.ByPriority.Low,
			},
			RecentIssues: issueItems,
			Summary: UserPersonalIssueReportSummaryStatisticsResponse{
				OpenIssuesCount:       stats.IssueReports.Summary.OpenIssuesCount,
				ResolvedIssuesCount:   stats.IssueReports.Summary.ResolvedIssuesCount,
				AverageResolutionDays: NewDecimal2(stats.IssueReports.Summary.AverageResolutionDays),
			},
		},
		Summary: UserPersonalSummaryStatisticsResponse{
			AccountCreatedDate: stats.Summary.AccountCreatedDate,
			AccountAge:         stats.Summary.AccountAge,
			LastLogin:          stats.Summary.LastLogin,
			HasActiveIssues:    stats.Summary.HasActiveIssues,
			HealthScore:        stats.Summary.HealthScore,
		},
	}
}
