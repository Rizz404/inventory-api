package user

import (
	"context"
	"log"
	"mime/multipart"
	"strings"
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/client/cloudinary"
	"github.com/Rizz404/inventory-api/internal/postgresql/mapper"
	"github.com/Rizz404/inventory-api/internal/utils"
	"github.com/oklog/ulid/v2"
)

// * Repository interface defines the contract for user data operations
type Repository interface {
	// * MUTATION
	CreateUser(ctx context.Context, payload *domain.User) (domain.User, error)
	BulkCreateUsers(ctx context.Context, users []domain.User) ([]domain.User, error)
	UpdateUser(ctx context.Context, userId string, payload *domain.UpdateUserPayload) (domain.User, error)
	DeleteUser(ctx context.Context, userId string) error
	BulkDeleteUsers(ctx context.Context, userIds []string) (domain.BulkDeleteUsers, error)
	UpdatePassword(ctx context.Context, userId string, hashedPassword string) error

	// * QUERY
	GetUsersPaginated(ctx context.Context, params domain.UserParams) ([]domain.User, error)
	GetUsersCursor(ctx context.Context, params domain.UserParams) ([]domain.User, error)
	GetUserById(ctx context.Context, userId string) (domain.User, error)
	GetUserByName(ctx context.Context, name string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	CheckUserExists(ctx context.Context, userId string) (bool, error)
	CheckNameExists(ctx context.Context, name string) (bool, error)
	CheckEmailExists(ctx context.Context, email string) (bool, error)
	CheckNameExistsExcluding(ctx context.Context, name string, excludeUserId string) (bool, error)
	CheckEmailExistsExcluding(ctx context.Context, email string, excludeUserId string) (bool, error)
	CountUsers(ctx context.Context, params domain.UserParams) (int64, error)
	GetUserStatistics(ctx context.Context) (domain.UserStatistics, error)
	GetUserPersonalStatistics(ctx context.Context, userId string) (domain.UserPersonalStatistics, error)

	// * Export
	GetUsersForExport(ctx context.Context, params domain.UserParams) ([]domain.User, error)
}

// * UserService interface defines the contract for user business operations
type UserService interface {
	// * MUTATION
	CreateUser(ctx context.Context, payload *domain.CreateUserPayload, avatarFile *multipart.FileHeader) (domain.UserResponse, error)
	BulkCreateUsers(ctx context.Context, payload *domain.BulkCreateUsersPayload) (domain.BulkCreateUsersResponse, error)
	UpdateUser(ctx context.Context, userId string, payload *domain.UpdateUserPayload, avatarFile *multipart.FileHeader) (domain.UserResponse, error)
	DeleteUser(ctx context.Context, userId string) error
	BulkDeleteUsers(ctx context.Context, payload *domain.BulkDeleteUsersPayload) (domain.BulkDeleteUsersResponse, error)
	ChangePassword(ctx context.Context, userId string, payload *domain.ChangePasswordPayload) error
	ChangeCurrentUserPassword(ctx context.Context, currentUserId string, payload *domain.ChangePasswordPayload) error

	// * QUERY
	GetUsersPaginated(ctx context.Context, params domain.UserParams) ([]domain.UserResponse, int64, error)
	GetUsersCursor(ctx context.Context, params domain.UserParams) ([]domain.UserResponse, error)
	GetUserById(ctx context.Context, userId string) (domain.UserResponse, error)
	GetUserByName(ctx context.Context, name string) (domain.UserResponse, error)
	GetUserByEmail(ctx context.Context, email string) (domain.UserResponse, error)
	CheckUserExists(ctx context.Context, userId string) (bool, error)
	CheckNameExists(ctx context.Context, name string) (bool, error)
	CheckEmailExists(ctx context.Context, email string) (bool, error)
	CountUsers(ctx context.Context, params domain.UserParams) (int64, error)
	GetUserStatistics(ctx context.Context) (domain.UserStatisticsResponse, error)
	GetUserPersonalStatistics(ctx context.Context, userId string) (domain.UserPersonalStatisticsResponse, error)

	// * Export
	ExportUserList(ctx context.Context, payload domain.ExportUserListPayload, params domain.UserParams, langCode string) ([]byte, string, error)
}

type Service struct {
	Repo             Repository
	CloudinaryClient *cloudinary.Client
}

// * Ensure Service implements UserService interface
var _ UserService = (*Service)(nil)

func NewService(r Repository, cloudinaryClient *cloudinary.Client) UserService {
	return &Service{
		Repo:             r,
		CloudinaryClient: cloudinaryClient,
	}
}

// * checkPasswordLength rejects passwords bcrypt cannot hash (>72 bytes) as a client error instead of a 500
func checkPasswordLength(password string) error {
	if len([]byte(password)) > 72 {
		return domain.ErrBadRequest("password must not exceed 72 bytes")
	}
	return nil
}

// * isOwnAvatarURL reports whether url is the Cloudinary avatar uploaded for userId (public ID "user-{id}-avatar")
func isOwnAvatarURL(url, userId string) bool {
	return strings.Contains(url, "user-"+userId+"-avatar")
}

// * deleteAvatarBestEffort removes an unreferenced avatar upload; errors are only logged
func (s *Service) deleteAvatarBestEffort(publicID string) {
	if publicID == "" || s.CloudinaryClient == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.CloudinaryClient.DeleteFile(ctx, publicID); err != nil {
		log.Printf("Warning: Failed to delete avatar %s: %v", publicID, err)
	}
}

// *===========================MUTATION===========================*
func (s *Service) CreateUser(ctx context.Context, payload *domain.CreateUserPayload, avatarFile *multipart.FileHeader) (domain.UserResponse, error) {
	if err := checkPasswordLength(payload.Password); err != nil {
		return domain.UserResponse{}, err
	}
	hashedPassword, err := utils.HashPassword(payload.Password)
	if err != nil {
		return domain.UserResponse{}, domain.ErrInternal(err)
	}

	// * Check if name or email already exists
	if nameExists, err := s.Repo.CheckNameExists(ctx, payload.Name); err != nil {
		return domain.UserResponse{}, err
	} else if nameExists {
		return domain.UserResponse{}, domain.ErrConflictWithKey(utils.ErrUserNameExistsKey)
	}

	if emailExists, err := s.Repo.CheckEmailExists(ctx, payload.Email); err != nil {
		return domain.UserResponse{}, err
	} else if emailExists {
		return domain.UserResponse{}, domain.ErrConflictWithKey(utils.ErrUserEmailExistsKey)
	}

	// Set default language if not provided
	preferredLang := "id-ID"
	if payload.PreferredLang != nil {
		preferredLang = *payload.PreferredLang
	}

	// * Handle avatar upload if file is provided
	var avatarURL *string
	tempAvatarPublicID := ""
	if avatarFile != nil {
		// Upload file to Cloudinary if client is available
		if s.CloudinaryClient != nil {
			// Generate temporary user ID for avatar naming
			tempUserID := "temp-" + ulid.Make().String()
			uploadConfig := cloudinary.GetAvatarUploadConfig()
			publicID := "user-" + tempUserID + "-avatar"
			uploadConfig.PublicID = &publicID

			uploadResult, err := s.CloudinaryClient.UploadSingleFile(ctx, avatarFile, uploadConfig)
			if err != nil {
				// Provide detailed error message
				errorMsg := "Failed to upload avatar: " + err.Error()
				return domain.UserResponse{}, domain.ErrBadRequest(errorMsg)
			}
			avatarURL = &uploadResult.SecureURL
			tempAvatarPublicID = uploadResult.PublicID
		} else {
			return domain.UserResponse{}, domain.ErrBadRequestWithKey(utils.ErrCloudinaryConfigKey)
		}
	} else if payload.AvatarURL != nil {
		// Use provided avatar URL from JSON/form data
		avatarURL = payload.AvatarURL
	}

	// * Set default IsActive if not provided
	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	// * Siapkan user baru
	newUser := domain.User{
		Name:          payload.Name,
		Email:         payload.Email,
		PasswordHash:  hashedPassword,
		FullName:      payload.FullName,
		Role:          payload.Role,
		EmployeeID:    payload.EmployeeID,
		PreferredLang: preferredLang,
		IsActive:      isActive,
		AvatarURL:     avatarURL,
	}

	createdUser, err := s.Repo.CreateUser(ctx, &newUser)
	if err != nil {
		s.deleteAvatarBestEffort(tempAvatarPublicID)
		// * Repository sudah menerjemahkan error (misal: conflict), jadi langsung kembalikan
		return domain.UserResponse{}, err
	}

	// * Update avatar public ID with actual user ID if file was uploaded
	if avatarFile != nil && s.CloudinaryClient != nil && avatarURL != nil {
		// Re-upload with correct public ID
		uploadConfig := cloudinary.GetAvatarUploadConfig()
		finalPublicID := "user-" + createdUser.ID + "-avatar"
		uploadConfig.PublicID = &finalPublicID

		uploadResult, err := s.CloudinaryClient.UploadSingleFile(ctx, avatarFile, uploadConfig)
		if err == nil {
			// Update user with final avatar URL
			updatePayload := &domain.UpdateUserPayload{
				AvatarURL: &uploadResult.SecureURL,
			}
			if updatedUser, err := s.Repo.UpdateUser(ctx, createdUser.ID, updatePayload); err == nil {
				createdUser = updatedUser
				// * Temp avatar is no longer referenced
				s.deleteAvatarBestEffort(tempAvatarPublicID)
			} else {
				// * User still points at the temp avatar; drop the unused final upload instead
				s.deleteAvatarBestEffort(uploadResult.PublicID)
			}
		}
		// Note: We don't return error here to avoid failing user creation if avatar re-upload fails
	}

	// * Convert to UserResponse using mapper
	return mapper.UserToResponse(&createdUser), nil
}

func (s *Service) BulkCreateUsers(ctx context.Context, payload *domain.BulkCreateUsersPayload) (domain.BulkCreateUsersResponse, error) {
	if payload == nil || len(payload.Users) == 0 {
		return domain.BulkCreateUsersResponse{}, domain.ErrBadRequest("users payload is required")
	}

	nameSeen := make(map[string]struct{})
	emailSeen := make(map[string]struct{})
	for _, userPayload := range payload.Users {
		if _, exists := nameSeen[userPayload.Name]; exists {
			return domain.BulkCreateUsersResponse{}, domain.ErrBadRequest("duplicate user name: " + userPayload.Name)
		}
		nameSeen[userPayload.Name] = struct{}{}

		if _, exists := emailSeen[userPayload.Email]; exists {
			return domain.BulkCreateUsersResponse{}, domain.ErrBadRequest("duplicate user email: " + userPayload.Email)
		}
		emailSeen[userPayload.Email] = struct{}{}
	}

	// Check all names and emails against database
	for name := range nameSeen {
		exists, err := s.Repo.CheckNameExists(ctx, name)
		if err != nil {
			return domain.BulkCreateUsersResponse{}, err
		}
		if exists {
			return domain.BulkCreateUsersResponse{}, domain.ErrConflictWithKey(utils.ErrUserNameExistsKey)
		}
	}

	for email := range emailSeen {
		exists, err := s.Repo.CheckEmailExists(ctx, email)
		if err != nil {
			return domain.BulkCreateUsersResponse{}, err
		}
		if exists {
			return domain.BulkCreateUsersResponse{}, domain.ErrConflictWithKey(utils.ErrUserEmailExistsKey)
		}
	}

	users := make([]domain.User, len(payload.Users))
	for i, userPayload := range payload.Users {
		if err := checkPasswordLength(userPayload.Password); err != nil {
			return domain.BulkCreateUsersResponse{}, err
		}
		hashedPassword, err := utils.HashPassword(userPayload.Password)
		if err != nil {
			return domain.BulkCreateUsersResponse{}, domain.ErrInternal(err)
		}

		preferredLang := "id-ID"
		if userPayload.PreferredLang != nil {
			preferredLang = *userPayload.PreferredLang
		}

		isActive := true
		if userPayload.IsActive != nil {
			isActive = *userPayload.IsActive
		}

		users[i] = domain.User{
			Name:          userPayload.Name,
			Email:         userPayload.Email,
			PasswordHash:  hashedPassword,
			FullName:      userPayload.FullName,
			Role:          userPayload.Role,
			EmployeeID:    userPayload.EmployeeID,
			PreferredLang: preferredLang,
			IsActive:      isActive,
			AvatarURL:     userPayload.AvatarURL,
		}
	}

	createdUsers, err := s.Repo.BulkCreateUsers(ctx, users)
	if err != nil {
		return domain.BulkCreateUsersResponse{}, err
	}

	response := domain.BulkCreateUsersResponse{
		Users: mapper.UsersToResponses(createdUsers),
	}

	return response, nil
}

func (s *Service) UpdateUser(ctx context.Context, userId string, payload *domain.UpdateUserPayload, avatarFile *multipart.FileHeader) (domain.UserResponse, error) {
	// Check if user exists
	existingUser, err := s.Repo.GetUserById(ctx, userId)
	if err != nil {
		return domain.UserResponse{}, err
	}

	// * Check name/email uniqueness if being updated
	if payload.Name != nil {
		if nameExists, err := s.Repo.CheckNameExistsExcluding(ctx, *payload.Name, userId); err != nil {
			return domain.UserResponse{}, err
		} else if nameExists {
			return domain.UserResponse{}, domain.ErrConflictWithKey(utils.ErrUserNameExistsKey)
		}
	}

	if payload.Email != nil {
		if emailExists, err := s.Repo.CheckEmailExistsExcluding(ctx, *payload.Email, userId); err != nil {
			return domain.UserResponse{}, err
		} else if emailExists {
			return domain.UserResponse{}, domain.ErrConflictWithKey(utils.ErrUserEmailExistsKey)
		}
	}

	// * Handle avatar update
	var shouldDeleteOldAvatar bool

	if avatarFile != nil {
		// Upload new avatar file
		if s.CloudinaryClient != nil {
			uploadConfig := cloudinary.GetAvatarUploadConfig()
			publicID := "user-" + userId + "-avatar"
			uploadConfig.PublicID = &publicID

			uploadResult, err := s.CloudinaryClient.UploadSingleFile(ctx, avatarFile, uploadConfig)
			if err != nil {
				// Provide detailed error message
				errorMsg := "Failed to upload avatar: " + err.Error()
				return domain.UserResponse{}, domain.ErrBadRequest(errorMsg)
			}

			// Set new avatar URL in payload
			payload.AvatarURL = &uploadResult.SecureURL
			// Note: Cloudinary will automatically overwrite old avatar due to same public ID
		} else {
			return domain.UserResponse{}, domain.ErrBadRequestWithKey(utils.ErrCloudinaryConfigKey)
		}
	} else if payload.AvatarURL != nil {
		// Handle avatar URL changes from JSON/form data
		if *payload.AvatarURL == "" || *payload.AvatarURL == "null" {
			// User wants to remove avatar
			payload.AvatarURL = nil
			shouldDeleteOldAvatar = true
		}
		// If payload.AvatarURL has a valid URL, it will be used as-is
	}

	// Use the UpdateUser method
	updatedUser, err := s.Repo.UpdateUser(ctx, userId, payload)
	if err != nil {
		return domain.UserResponse{}, err
	}

	// * Delete old avatar from Cloudinary if needed
	if shouldDeleteOldAvatar && s.CloudinaryClient != nil && existingUser.AvatarURL != nil && *existingUser.AvatarURL != "" {
		// Only delete if the old avatar was stored in Cloudinary (contains our public ID pattern)
		if isOwnAvatarURL(*existingUser.AvatarURL, userId) {
			_ = s.CloudinaryClient.DeleteFile(ctx, cloudinary.ExtractPublicIDFromURL(*existingUser.AvatarURL))
			// Note: We don't return error here to avoid failing user update if avatar deletion fails
		}
	}

	// * Convert to UserResponse using mapper
	return mapper.UserToResponse(&updatedUser), nil
}

func (s *Service) DeleteUser(ctx context.Context, userId string) error {
	err := s.Repo.DeleteUser(ctx, userId)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) BulkDeleteUsers(ctx context.Context, payload *domain.BulkDeleteUsersPayload) (domain.BulkDeleteUsersResponse, error) {
	// * Validate that IDs are provided
	if len(payload.IDS) == 0 {
		return domain.BulkDeleteUsersResponse{}, domain.ErrBadRequest("user IDs are required")
	}

	// * Perform bulk delete operation
	result, err := s.Repo.BulkDeleteUsers(ctx, payload.IDS)
	if err != nil {
		return domain.BulkDeleteUsersResponse{}, err
	}

	// * Convert to response
	response := domain.BulkDeleteUsersResponse{
		RequestedIDS: result.RequestedIDS,
		DeletedIDS:   result.DeletedIDS,
	}

	return response, nil
}

// ChangePassword allows an admin (or authorized) to change another user's password without needing the old password.
func (s *Service) ChangePassword(ctx context.Context, userId string, payload *domain.ChangePasswordPayload) error {
	// Ensure user exists
	_, err := s.Repo.GetUserById(ctx, userId)
	if err != nil {
		return err
	}

	// Hash new password
	if err := checkPasswordLength(payload.NewPassword); err != nil {
		return err
	}
	hashed, err := utils.HashPassword(payload.NewPassword)
	if err != nil {
		return domain.ErrInternal(err)
	}

	// Update repository
	if err := s.Repo.UpdatePassword(ctx, userId, hashed); err != nil {
		return err
	}
	return nil
}

// ChangeCurrentUserPassword allows a user to change their own password by providing the old password.
func (s *Service) ChangeCurrentUserPassword(ctx context.Context, currentUserId string, payload *domain.ChangePasswordPayload) error {
	// Get existing user
	existingUser, err := s.Repo.GetUserById(ctx, currentUserId)
	if err != nil {
		return err
	}

	// Verify old password matches
	if !utils.CheckPasswordHash(payload.OldPassword, existingUser.PasswordHash) {
		return domain.ErrBadRequestWithKey(utils.ErrInvalidOldPasswordKey)
	}

	// Hash new password
	if err := checkPasswordLength(payload.NewPassword); err != nil {
		return err
	}
	hashed, err := utils.HashPassword(payload.NewPassword)
	if err != nil {
		return domain.ErrInternal(err)
	}

	// Update password
	if err := s.Repo.UpdatePassword(ctx, currentUserId, hashed); err != nil {
		return err
	}

	return nil
}

// *===========================QUERY===========================*
func (s *Service) GetUsersPaginated(ctx context.Context, params domain.UserParams) ([]domain.UserResponse, int64, error) {
	users, err := s.Repo.GetUsersPaginated(ctx, params)
	if err != nil {
		return nil, 0, err
	}

	// * Hanya hitung total jika pagination-nya offset
	count, err := s.Repo.CountUsers(ctx, params)
	if err != nil {
		return nil, 0, err
	}

	// * Convert to UserResponse using mapper
	userResponses := mapper.UsersToResponses(users)

	return userResponses, count, nil
}

func (s *Service) GetUsersCursor(ctx context.Context, params domain.UserParams) ([]domain.UserResponse, error) {
	users, err := s.Repo.GetUsersCursor(ctx, params)
	if err != nil {
		return nil, err
	}

	// * Convert to UserResponse using mapper
	userResponses := mapper.UsersToResponses(users)

	return userResponses, nil
}

func (s *Service) GetUserById(ctx context.Context, userId string) (domain.UserResponse, error) {
	user, err := s.Repo.GetUserById(ctx, userId)
	if err != nil {
		return domain.UserResponse{}, err
	}

	// * Convert to UserResponse using mapper
	return mapper.UserToResponse(&user), nil
}

func (s *Service) GetUserByName(ctx context.Context, name string) (domain.UserResponse, error) {
	user, err := s.Repo.GetUserByName(ctx, name)
	if err != nil {
		return domain.UserResponse{}, err
	}

	// * Convert to UserResponse using mapper
	return mapper.UserToResponse(&user), nil
}

func (s *Service) GetUserByEmail(ctx context.Context, email string) (domain.UserResponse, error) {
	user, err := s.Repo.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.UserResponse{}, err
	}

	// * Convert to UserResponse using mapper
	return mapper.UserToResponse(&user), nil
}

func (s *Service) CheckUserExists(ctx context.Context, userId string) (bool, error) {
	exists, err := s.Repo.CheckUserExists(ctx, userId)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *Service) CheckNameExists(ctx context.Context, name string) (bool, error) {
	exists, err := s.Repo.CheckNameExists(ctx, name)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *Service) CheckEmailExists(ctx context.Context, email string) (bool, error) {
	exists, err := s.Repo.CheckEmailExists(ctx, email)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (s *Service) CountUsers(ctx context.Context, params domain.UserParams) (int64, error) {
	count, err := s.Repo.CountUsers(ctx, params)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *Service) GetUserStatistics(ctx context.Context) (domain.UserStatisticsResponse, error) {
	stats, err := s.Repo.GetUserStatistics(ctx)
	if err != nil {
		return domain.UserStatisticsResponse{}, err
	}

	// Convert to UserStatisticsResponse using mapper
	return mapper.StatisticsToResponse(&stats), nil
}

func (s *Service) GetUserPersonalStatistics(ctx context.Context, userId string) (domain.UserPersonalStatisticsResponse, error) {
	// Verify user exists
	user, err := s.Repo.GetUserById(ctx, userId)
	if err != nil {
		return domain.UserPersonalStatisticsResponse{}, err
	}

	// Get personal statistics
	stats, err := s.Repo.GetUserPersonalStatistics(ctx, userId)
	if err != nil {
		return domain.UserPersonalStatisticsResponse{}, err
	}

	// Set user info
	stats.UserID = user.ID
	stats.UserName = user.Name
	stats.Role = user.Role

	// Convert to response using mapper
	return mapper.PersonalStatisticsToResponse(&stats), nil
}
