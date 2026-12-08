package mapper

import (
	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/postgresql/gorm/model"
)

// *==================== Model conversions ====================
func ToModelUser(d *domain.User) model.User {
	return model.User{
		Name:          d.Name,
		Email:         d.Email,
		PasswordHash:  d.PasswordHash,
		FullName:      d.FullName,
		Role:          d.Role,
		EmployeeID:    d.EmployeeID,
		PreferredLang: d.PreferredLang,
		IsActive:      d.IsActive,
		AvatarURL:     d.AvatarURL,
		PhoneNumber:   d.PhoneNumber,
		FCMToken:      d.FCMToken,
		LastLogin:     d.LastLogin,
	}
}

func ToModelUserForCreate(d *domain.User) model.User {
	return model.User{
		Name:          d.Name,
		Email:         d.Email,
		PasswordHash:  d.PasswordHash,
		FullName:      d.FullName,
		Role:          d.Role,
		EmployeeID:    d.EmployeeID,
		PreferredLang: d.PreferredLang,
		IsActive:      d.IsActive,
		AvatarURL:     d.AvatarURL,
		PhoneNumber:   d.PhoneNumber,
		FCMToken:      d.FCMToken,
		LastLogin:     d.LastLogin,
	}
}

// *==================== Entity conversions ====================
func ToDomainUser(m *model.User) domain.User {
	return domain.User{
		ID:            m.ID.String(),
		Name:          m.Name,
		Email:         m.Email,
		PasswordHash:  m.PasswordHash,
		FullName:      m.FullName,
		Role:          m.Role,
		EmployeeID:    m.EmployeeID,
		PreferredLang: m.PreferredLang,
		IsActive:      m.IsActive,
		AvatarURL:     m.AvatarURL,
		PhoneNumber:   m.PhoneNumber,
		FCMToken:      m.FCMToken,
		LastLogin:     m.LastLogin,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}

func ToDomainUsers(models []model.User) []domain.User {
	if len(models) == 0 {
		return []domain.User{}
	}
	users := make([]domain.User, len(models))
	for i, m := range models {
		users[i] = ToDomainUser(&m)
	}
	return users
}

// *==================== Update Map conversions (Harus snake case karena untuk database) ====================
func ToModelUserUpdateMap(payload *domain.UpdateUserPayload) map[string]any {
	updates := make(map[string]any)

	if payload.Name != nil {
		updates["name"] = *payload.Name
	}
	if payload.Email != nil {
		updates["email"] = *payload.Email
	}
	if payload.FullName != nil {
		updates["full_name"] = *payload.FullName
	}
	if payload.Role != nil {
		updates["role"] = *payload.Role
	}
	if payload.EmployeeID != nil {
		updates["employee_id"] = payload.EmployeeID
	}
	if payload.PreferredLang != nil {
		updates["preferred_lang"] = *payload.PreferredLang
	}
	if payload.IsActive != nil {
		updates["is_active"] = *payload.IsActive
	}
	if payload.AvatarURL != nil {
		updates["avatar_url"] = payload.AvatarURL
	}
	if payload.FCMToken != nil {
		updates["fcm_token"] = payload.FCMToken
	}

	return updates
}

func MapUserSortFieldToColumn(field domain.UserSortField) string {
	columnMap := map[domain.UserSortField]string{
		domain.UserSortByName:       "name",
		domain.UserSortByFullName:   "full_name",
		domain.UserSortByEmail:      "email",
		domain.UserSortByRole:       "role",
		domain.UserSortByEmployeeID: "employee_id",
		domain.UserSortByIsActive:   "is_active",
		domain.UserSortByCreatedAt:  "created_at",
		domain.UserSortByUpdatedAt:  "updated_at",
	}

	if column, exists := columnMap[field]; exists {
		return column
	}
	return "created_at"
}
