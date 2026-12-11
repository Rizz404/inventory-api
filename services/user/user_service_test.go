package user

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Rizz404/inventory-api/domain"
)

type fakeRepo struct {
	Repository
	updated *domain.UpdateUserPayload
}

func (f *fakeRepo) GetUserById(ctx context.Context, id string) (domain.User, error) {
	url := "https://res.cloudinary.com/demo/image/upload/v1/sigma-asset/avatars/user-" + id + "-avatar.webp"
	return domain.User{ID: id, AvatarURL: &url}, nil
}

func (f *fakeRepo) UpdateUser(ctx context.Context, id string, p *domain.UpdateUserPayload) (domain.User, error) {
	f.updated = p
	return domain.User{ID: id}, nil
}

func (f *fakeRepo) UpdatePassword(ctx context.Context, id, hash string) error { return nil }

func TestPasswordOver72BytesIsBadRequest(t *testing.T) {
	svc := NewService(&fakeRepo{}, nil)
	err := svc.ChangePassword(context.Background(), "u1", &domain.ChangePasswordPayload{NewPassword: strings.Repeat("é", 37)})
	var appErr *domain.AppError
	if !errors.As(err, &appErr) || appErr.Code != 400 {
		t.Fatalf("want 400, got %v", err)
	}
	if err := svc.ChangePassword(context.Background(), "u1", &domain.ChangePasswordPayload{NewPassword: strings.Repeat("a", 72)}); err != nil {
		t.Fatalf("72 bytes must be accepted: %v", err)
	}
}

func TestIsOwnAvatarURL(t *testing.T) {
	if !isOwnAvatarURL("https://res.cloudinary.com/demo/image/upload/v1/sigma-asset/avatars/user-01ABC-avatar.webp", "01ABC") {
		t.Fatal("uploaded avatar URL must match")
	}
	if isOwnAvatarURL("https://example.com/user_01ABC_avatar.png", "01ABC") || isOwnAvatarURL("https://res.cloudinary.com/x/user-01XYZ-avatar.webp", "01ABC") {
		t.Fatal("foreign URL must not match")
	}
}

func TestUpdateUserAvatarRemovalClearsURL(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo, nil)
	empty := ""
	if _, err := svc.UpdateUser(context.Background(), "u1", &domain.UpdateUserPayload{AvatarURL: &empty}, nil); err != nil {
		t.Fatal(err)
	}
	if repo.updated.AvatarURL != nil {
		t.Fatalf("avatar should be cleared, got %v", *repo.updated.AvatarURL)
	}
}
