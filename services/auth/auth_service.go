package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"log"
	"math/big"
	"sync"
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/client/smtp"
	"github.com/Rizz404/inventory-api/internal/utils"
)

type Repository interface {
	// * MUTATION
	CreateUser(ctx context.Context, payload *domain.User) (domain.User, error)
	UpdateUserPassword(ctx context.Context, email, passwordHash string) error
	UpdateLastLogin(ctx context.Context, userId string) error

	// * QUERY
	GetUserById(ctx context.Context, userId string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	CheckUserExists(ctx context.Context, userId string) (bool, error)
	CheckNameExists(ctx context.Context, name string) (bool, error)
	CheckEmailExists(ctx context.Context, email string) (bool, error)
}

// resetCodeEntry stores reset code with expiration
type resetCodeEntry struct {
	Code           string
	Email          string
	ExpiresAt      time.Time
	FailedAttempts int
}

// * maxResetCodeAttempts bounds guessing of the 6-digit code before the entry is discarded
const maxResetCodeAttempts = 5

// * checkPasswordLength rejects passwords bcrypt cannot hash (>72 bytes) as a client error instead of a 500
func checkPasswordLength(password string) error {
	if len([]byte(password)) > 72 {
		return domain.ErrBadRequest("password must not exceed 72 bytes")
	}
	return nil
}

type Service struct {
	Repo       Repository
	SMTPClient *smtp.Client
	resetMu    sync.Mutex
	resetCodes map[string]resetCodeEntry // email -> resetCodeEntry, guarded by resetMu
}

func NewService(r Repository, smtpClient *smtp.Client) *Service {
	return &Service{
		Repo:       r,
		SMTPClient: smtpClient,
	}
}

// *===========================MUTATION===========================*

func (s *Service) Register(ctx context.Context, payload *domain.RegisterPayload) (domain.User, error) {
	if err := checkPasswordLength(payload.Password); err != nil {
		return domain.User{}, err
	}
	hashedPassword, err := utils.HashPassword(payload.Password)
	if err != nil {
		return domain.User{}, domain.ErrInternal(err)
	}

	// * Check if name or email already exists
	if nameExists, err := s.Repo.CheckNameExists(ctx, payload.Name); err != nil {
		return domain.User{}, err
	} else if nameExists {
		return domain.User{}, domain.ErrConflictWithKey(utils.ErrUserNameExistsKey)
	}

	if emailExists, err := s.Repo.CheckEmailExists(ctx, payload.Email); err != nil {
		return domain.User{}, err
	} else if emailExists {
		return domain.User{}, domain.ErrConflictWithKey(utils.ErrUserEmailExistsKey)
	}

	// * Siapkan user baru
	newUser := domain.User{
		Name:         payload.Name,
		Email:        payload.Email,
		PasswordHash: hashedPassword,
		Role:         domain.RoleEmployee,
	}

	createdUser, err := s.Repo.CreateUser(ctx, &newUser)
	if err != nil {
		return domain.User{}, err
	}

	return createdUser, nil
}

func (s *Service) Login(ctx context.Context, payload *domain.LoginPayload) (domain.AuthResponse, error) {
	// Search by email
	user, err := s.Repo.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrUnauthorizedWithKey(utils.ErrInvalidCredentialsKey)
	}

	// Verify password first so inactive accounts are indistinguishable without the right password
	passwordIsValid := utils.CheckPasswordHash(payload.Password, user.PasswordHash)
	if !passwordIsValid {
		return domain.AuthResponse{}, domain.ErrUnauthorizedWithKey(utils.ErrInvalidCredentialsKey)
	}

	// Check if user is active
	if !user.IsActive {
		return domain.AuthResponse{}, domain.ErrUnauthorizedWithKey(utils.ErrUserNotFoundKey) // * Use generic message for security
	}

	// Create JWT payload with available fields
	jwtPayload := &utils.CreateJWTPayload{
		IDUser:   user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     string(user.Role), // Convert UserRole to string
		IsActive: user.IsActive,
	}

	accessToken, err := utils.CreateAccessToken(jwtPayload)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrInternal(err)
	}

	refreshToken, err := utils.CreateRefreshToken(jwtPayload.IDUser)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrInternal(err)
	}

	// Update last login timestamp (fire and forget, don't block login on failure)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("UpdateLastLogin panic: %v", r)
			}
		}()
		_ = s.Repo.UpdateLastLogin(context.Background(), user.ID)
	}()

	// Get current time for last login in response
	now := time.Now().UTC()

	// Create user response
	userResponse := domain.UserResponse{
		ID:            user.ID,
		Name:          user.Name,
		Email:         user.Email,
		FullName:      user.FullName,
		Role:          user.Role,
		EmployeeID:    user.EmployeeID,
		PreferredLang: user.PreferredLang,
		IsActive:      user.IsActive,
		AvatarURL:     user.AvatarURL,
		PhoneNumber:   user.PhoneNumber,
		FCMToken:      user.FCMToken,
		LastLogin:     &now,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}

	authResponse := domain.AuthResponse{
		User:         userResponse,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return authResponse, nil
}

func (s *Service) RefreshToken(ctx context.Context, payload *domain.RefreshTokenPayload) (domain.AuthResponse, error) {
	// Validate refresh token
	claims, err := utils.ValidateRefreshToken(payload.RefreshToken)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrUnauthorizedWithKey(utils.ErrTokenInvalidKey)
	}

	// Check if user still exists and is active
	exists, err := s.Repo.CheckUserExists(ctx, claims.IDUser)
	if err != nil {
		return domain.AuthResponse{}, err
	}
	if !exists {
		return domain.AuthResponse{}, domain.ErrUnauthorizedWithKey(utils.ErrUserNotFoundKey)
	}

	// Get fresh user data by ID (refresh token only contains user ID)
	user, err := s.Repo.GetUserById(ctx, claims.IDUser)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrUnauthorizedWithKey(utils.ErrUserNotFoundKey)
	}

	// Check if user is still active
	if !user.IsActive {
		return domain.AuthResponse{}, domain.ErrUnauthorizedWithKey(utils.ErrUserNotFoundKey)
	}

	// Create new tokens with fresh user data
	jwtPayload := &utils.CreateJWTPayload{
		IDUser:   user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Role:     string(user.Role),
		IsActive: user.IsActive,
	}

	accessToken, err := utils.CreateAccessToken(jwtPayload)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrInternal(err)
	}

	refreshToken, err := utils.CreateRefreshToken(user.ID)
	if err != nil {
		return domain.AuthResponse{}, domain.ErrInternal(err)
	}

	// Create user response
	userResponse := domain.UserResponse{
		ID:            user.ID,
		Name:          user.Name,
		Email:         user.Email,
		FullName:      user.FullName,
		Role:          user.Role,
		EmployeeID:    user.EmployeeID,
		PreferredLang: user.PreferredLang,
		IsActive:      user.IsActive,
		AvatarURL:     user.AvatarURL,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}

	authResponse := domain.AuthResponse{
		User:         userResponse,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return authResponse, nil
}

// ForgotPassword generates and sends a password reset code to the user's email
func (s *Service) ForgotPassword(ctx context.Context, payload *domain.ForgotPasswordPayload) (string, error) {
	// Check if SMTP is enabled
	if s.SMTPClient == nil || !s.SMTPClient.IsEnabled() {
		return "", domain.ErrInternalWithMessage("Email service is not available")
	}

	// Check if user exists
	user, err := s.Repo.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		// Return success even if email doesn't exist (security: don't reveal if email exists)
		return "If the email exists, a reset code will be sent", nil
	}

	// Generate 6-digit code
	code, err := s.generateResetCode()
	if err != nil {
		return "", domain.ErrInternal(err)
	}

	// Store code with 15 minutes expiration
	s.resetMu.Lock()
	s.sweepExpiredResetCodesLocked()
	if s.resetCodes == nil {
		s.resetCodes = make(map[string]resetCodeEntry)
	}
	// * Re-requesting a code must not reset the guess budget, otherwise "request, guess 5x" loops forever.
	// * Exhausted entries are kept (with an empty code) until they expire, so they keep blocking.
	entry := resetCodeEntry{
		Code:      code,
		Email:     payload.Email,
		ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
	}
	if prev, ok := s.resetCodes[payload.Email]; ok {
		entry.FailedAttempts = prev.FailedAttempts
		entry.ExpiresAt = prev.ExpiresAt
	}
	if entry.FailedAttempts >= maxResetCodeAttempts {
		s.resetMu.Unlock()
		return "If the email exists, a reset code will be sent", nil
	}
	s.resetCodes[payload.Email] = entry
	s.resetMu.Unlock()

	// Send email
	userName := user.Name
	if user.FullName != "" {
		userName = user.FullName
	}

	if err := s.SMTPClient.SendPasswordResetEmail(ctx, payload.Email, code, userName); err != nil {
		return "", domain.ErrInternalWithKey(utils.ErrEmailSendFailedKey)
	}

	return "If the email exists, a reset code will be sent", nil
}

// * resetCodeStatus results of checkResetCode
type resetCodeStatus int

const (
	resetCodeValid resetCodeStatus = iota
	resetCodeMissing
	resetCodeExpired
	resetCodeMismatch
)

// checkResetCode compares in constant time, counts failures and drops the entry after maxResetCodeAttempts
func (s *Service) checkResetCode(email, code string) resetCodeStatus {
	s.resetMu.Lock()
	defer s.resetMu.Unlock()
	s.sweepExpiredResetCodesLocked()

	entry, ok := s.resetCodes[email]
	if !ok {
		return resetCodeMissing
	}
	if time.Now().UTC().After(entry.ExpiresAt) {
		delete(s.resetCodes, email)
		return resetCodeExpired
	}
	if entry.FailedAttempts >= maxResetCodeAttempts || subtle.ConstantTimeCompare([]byte(entry.Code), []byte(code)) != 1 {
		entry.FailedAttempts++
		if entry.FailedAttempts >= maxResetCodeAttempts {
			// * Burn the code but keep the entry until expiry so the budget can't be reset by re-requesting
			entry.Code = ""
		}
		s.resetCodes[email] = entry
		return resetCodeMismatch
	}
	return resetCodeValid
}

// sweepExpiredResetCodesLocked removes expired entries; caller must hold resetMu
func (s *Service) sweepExpiredResetCodesLocked() {
	now := time.Now().UTC()
	for email, entry := range s.resetCodes {
		if now.After(entry.ExpiresAt) {
			delete(s.resetCodes, email)
		}
	}
}

// VerifyResetCode verifies the password reset code
func (s *Service) VerifyResetCode(ctx context.Context, payload *domain.VerifyResetCodePayload) (domain.VerifyResetCodeResponse, error) {
	return domain.VerifyResetCodeResponse{Valid: s.checkResetCode(payload.Email, payload.Code) == resetCodeValid}, nil
}

// ResetPassword resets the user's password using the verification code
func (s *Service) ResetPassword(ctx context.Context, payload *domain.ResetPasswordPayload) (string, error) {
	// Verify code first
	switch s.checkResetCode(payload.Email, payload.Code) {
	case resetCodeMissing:
		return "", domain.ErrBadRequestWithKey(utils.ErrResetCodeNotFoundKey)
	case resetCodeExpired:
		return "", domain.ErrBadRequestWithKey(utils.ErrResetCodeExpiredKey)
	case resetCodeMismatch:
		return "", domain.ErrBadRequestWithKey(utils.ErrResetCodeInvalidKey)
	}

	if err := checkPasswordLength(payload.NewPassword); err != nil {
		return "", err
	}

	// Check if user exists
	_, err := s.Repo.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		return "", domain.ErrNotFoundWithKey(utils.ErrUserNotFoundKey)
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(payload.NewPassword)
	if err != nil {
		return "", domain.ErrInternal(err)
	}

	// Update password
	if err := s.Repo.UpdateUserPassword(ctx, payload.Email, hashedPassword); err != nil {
		return "", err
	}

	// Delete used reset code
	s.resetMu.Lock()
	delete(s.resetCodes, payload.Email)
	s.resetMu.Unlock()

	return "Password reset successfully", nil
}

// generateResetCode generates a uniformly random 6-digit code
func (s *Service) generateResetCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// *===========================QUERY===========================*
