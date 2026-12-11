package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/utils"
)

type fakeRepo struct {
	Repository
	user domain.User
}

func (f *fakeRepo) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	if email != f.user.Email {
		return domain.User{}, errors.New("not found")
	}
	return f.user, nil
}

func (f *fakeRepo) UpdateUserPassword(ctx context.Context, email, hash string) error { return nil }
func (f *fakeRepo) UpdateLastLogin(ctx context.Context, id string) error             { return nil }

func appCode(err error) int {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return 0
}

func TestResetCodeLockoutAfterFailedAttempts(t *testing.T) {
	s := NewService(&fakeRepo{user: domain.User{Email: "a@b.c"}}, nil)
	s.resetCodes = map[string]resetCodeEntry{"a@b.c": {Code: "123456", ExpiresAt: time.Now().UTC().Add(time.Minute)}}

	for i := 0; i < maxResetCodeAttempts; i++ {
		res, _ := s.VerifyResetCode(context.Background(), &domain.VerifyResetCodePayload{Email: "a@b.c", Code: "000000"})
		if res.Valid {
			t.Fatal("wrong code accepted")
		}
	}
	// * correct code no longer works after lockout
	if _, err := s.ResetPassword(context.Background(), &domain.ResetPasswordPayload{Email: "a@b.c", Code: "123456", NewPassword: "newpass123"}); err == nil {
		t.Fatal("expected entry to be discarded after max attempts")
	}
}

func TestExhaustedResetCodeStaysBlockedUntilExpiry(t *testing.T) {
	s := NewService(&fakeRepo{user: domain.User{Email: "a@b.c"}}, nil)
	s.resetCodes = map[string]resetCodeEntry{"a@b.c": {Code: "123456", ExpiresAt: time.Now().UTC().Add(time.Minute)}}
	for i := 0; i < maxResetCodeAttempts; i++ {
		s.checkResetCode("a@b.c", "000000")
	}
	entry, ok := s.resetCodes["a@b.c"]
	if !ok || entry.Code != "" || entry.FailedAttempts < maxResetCodeAttempts {
		t.Fatalf("exhausted entry must be kept burned until expiry, got %+v (present=%v)", entry, ok)
	}
	// * Even if a fresh code were re-issued into this entry, the attempt budget is already spent
	entry.Code = "654321"
	s.resetCodes["a@b.c"] = entry
	if s.checkResetCode("a@b.c", "654321") == resetCodeValid {
		t.Fatal("exhausted budget must keep rejecting codes")
	}
}

func TestResetPasswordRejectsLongPassword(t *testing.T) {
	s := NewService(&fakeRepo{user: domain.User{Email: "a@b.c"}}, nil)
	s.resetCodes = map[string]resetCodeEntry{"a@b.c": {Code: "123456", ExpiresAt: time.Now().UTC().Add(time.Minute)}}
	_, err := s.ResetPassword(context.Background(), &domain.ResetPasswordPayload{Email: "a@b.c", Code: "123456", NewPassword: strings.Repeat("x", 73)})
	if appCode(err) != 400 {
		t.Fatalf("want 400, got %v", err)
	}
}

func TestGenerateResetCodeFormat(t *testing.T) {
	s := NewService(nil, nil)
	for i := 0; i < 50; i++ {
		code, err := s.generateResetCode()
		if err != nil || len(code) != 6 {
			t.Fatalf("bad code %q %v", code, err)
		}
	}
}

func TestLoginInactiveWrongPasswordIsInvalidCredentials(t *testing.T) {
	hash, err := utils.HashPassword("right")
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(&fakeRepo{user: domain.User{Email: "a@b.c", PasswordHash: hash, IsActive: false}}, nil)

	_, err = s.Login(context.Background(), &domain.LoginPayload{Email: "a@b.c", Password: "wrong"})
	var appErr *domain.AppError
	if !errors.As(err, &appErr) || appErr.MessageKey != utils.ErrInvalidCredentialsKey {
		t.Fatalf("want invalid credentials, got %v", err)
	}
	_, err = s.Login(context.Background(), &domain.LoginPayload{Email: "a@b.c", Password: "right"})
	if !errors.As(err, &appErr) || appErr.MessageKey != utils.ErrUserNotFoundKey {
		t.Fatalf("want inactive error for correct password, got %v", err)
	}
}
