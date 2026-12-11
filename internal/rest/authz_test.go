package rest

import (
	"context"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Rizz404/inventory-api/domain"
	"github.com/Rizz404/inventory-api/internal/rest/middleware"
	"github.com/Rizz404/inventory-api/internal/utils"
	"github.com/Rizz404/inventory-api/services/notification"
	"github.com/Rizz404/inventory-api/services/user"
	"github.com/gofiber/fiber/v2"
)

// * Fakes embed the service interface so only methods a test reaches need an implementation

type fakeUserService struct {
	user.UserService
	lastUpdate *domain.UpdateUserPayload
}

func (f *fakeUserService) UpdateUser(_ context.Context, id string, p *domain.UpdateUserPayload, _ *multipart.FileHeader) (domain.UserResponse, error) {
	f.lastUpdate = p
	return domain.UserResponse{ID: id}, nil
}
func (f *fakeUserService) DeleteUser(context.Context, string) error { return nil }
func (f *fakeUserService) ChangePassword(context.Context, string, *domain.ChangePasswordPayload) error {
	return nil
}
func (f *fakeUserService) GetUsersPaginated(context.Context, domain.UserParams) ([]domain.UserResponse, int64, error) {
	return nil, 0, nil
}
func (f *fakeUserService) GetUserByEmail(context.Context, string) (domain.UserResponse, error) {
	return domain.UserResponse{}, nil
}
func (f *fakeUserService) ExportUserList(context.Context, domain.ExportUserListPayload, domain.UserParams, string) ([]byte, string, error) {
	return []byte("x"), "users.xlsx", nil
}

type fakeNotificationService struct {
	notification.NotificationService
	lastParams domain.NotificationParams
	owner      string
}

func (f *fakeNotificationService) GetNotificationsPaginated(_ context.Context, p domain.NotificationParams, _ string) ([]domain.NotificationResponse, int64, error) {
	f.lastParams = p
	return nil, 0, nil
}
func (f *fakeNotificationService) GetNotificationById(_ context.Context, id string, _ string) (domain.NotificationResponse, error) {
	return domain.NotificationResponse{ID: id, UserID: f.owner}, nil
}
func (f *fakeNotificationService) CheckNotificationExists(context.Context, string) (bool, error) {
	return true, nil
}

type usersByID map[string]domain.User

func (u usersByID) GetUserById(_ context.Context, id string) (domain.User, error) {
	if x, ok := u[id]; ok {
		return x, nil
	}
	return domain.User{}, domain.ErrNotFound("user")
}

type authzEnv struct {
	app    *fiber.App
	users  *fakeUserService
	notifs *fakeNotificationService
	tokens map[domain.UserRole]string
}

func newAuthzEnv(t *testing.T) *authzEnv {
	t.Helper()
	t.Setenv("JWT_ACCESS_SECRET", "access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "refresh-secret")

	people := usersByID{
		"admin":    {ID: "admin", Role: domain.RoleAdmin, IsActive: true},
		"staff":    {ID: "staff", Role: domain.RoleStaff, IsActive: true},
		"employee": {ID: "employee", Role: domain.RoleEmployee, IsActive: true},
	}
	middleware.SetUserStatusChecker(people)
	t.Cleanup(func() { middleware.SetUserStatusChecker(nil) })

	env := &authzEnv{
		app:    fiber.New(),
		users:  &fakeUserService{},
		notifs: &fakeNotificationService{owner: "admin"},
		tokens: map[domain.UserRole]string{},
	}
	for _, u := range people {
		tok, err := utils.CreateAccessToken(&utils.CreateJWTPayload{IDUser: u.ID, Role: string(u.Role), IsActive: true})
		if err != nil {
			t.Fatal(err)
		}
		env.tokens[u.Role] = tok
	}
	NewUserHandler(env.app, env.users)
	NewNotificationHandler(env.app, env.notifs)
	return env
}

func (e *authzEnv) call(t *testing.T, method, path string, role domain.UserRole, body string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if role != "" {
		req.Header.Set("Authorization", "Bearer "+e.tokens[role])
	}
	res, err := e.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	return res.StatusCode
}

func TestUserRouteAuthorization(t *testing.T) {
	env := newAuthzEnv(t)
	const anon domain.UserRole = ""

	cases := []struct {
		method, path, body string
		role               domain.UserRole
		want               int
	}{
		// * C1: anonymous update/delete
		{"PATCH", "/users/victim", `{"role":"Admin"}`, anon, 401},
		{"DELETE", "/users/victim", "", anon, 401},
		// * Non-admins can't manage other accounts
		{"PATCH", "/users/victim", `{"role":"Admin"}`, domain.RoleEmployee, 403},
		{"PATCH", "/users/victim", `{"isActive":false}`, domain.RoleStaff, 403},
		{"DELETE", "/users/victim", "", domain.RoleEmployee, 403},
		// * C3: password reset of another account
		{"PATCH", "/users/victim/password", `{"oldPassword":"x","newPassword":"pwnedpass1"}`, domain.RoleEmployee, 403},
		// * Admin keeps working
		{"PATCH", "/users/victim", `{"role":"Staff"}`, domain.RoleAdmin, 200},
		{"DELETE", "/users/victim", "", domain.RoleAdmin, 200},
		{"PATCH", "/users/victim/password", `{"oldPassword":"x","newPassword":"newpassword1"}`, domain.RoleAdmin, 200},
		// * Reads require a token but no particular role
		{"GET", "/users", "", anon, 401},
		{"GET", "/users/email/a@b.c", "", anon, 401},
		{"GET", "/users", "", domain.RoleEmployee, 200},
		// * Export of all users' PII is limited to admin/staff
		{"POST", "/users/export/list", `{"format":"excel"}`, domain.RoleEmployee, 403},
	}
	for _, tc := range cases {
		if got := env.call(t, tc.method, tc.path, tc.role, tc.body); got != tc.want {
			t.Errorf("%s %s as %q: got %d, want %d", tc.method, tc.path, tc.role, got, tc.want)
		}
	}
}

func TestProfileUpdateCannotChangeRoleOrStatus(t *testing.T) {
	// * C2: self-escalation through /users/profile
	env := newAuthzEnv(t)
	code := env.call(t, "PATCH", "/users/profile", domain.RoleEmployee, `{"role":"Admin","isActive":true,"fcmToken":"tok"}`)
	if code != 200 {
		t.Fatalf("profile update: got %d", code)
	}
	p := env.users.lastUpdate
	if p == nil || p.Role != nil || p.IsActive != nil {
		t.Fatalf("role/isActive must be stripped, got %+v", p)
	}
	if p.FCMToken == nil || *p.FCMToken != "tok" {
		t.Errorf("fcmToken update must still pass through (mobile client relies on it)")
	}
}

func TestNotificationsScopedToCaller(t *testing.T) {
	env := newAuthzEnv(t)

	if got := env.call(t, "GET", "/notifications", "", ""); got != 401 {
		t.Errorf("anonymous list: got %d, want 401", got)
	}

	// * Employee asking for someone else's notifications only gets their own
	env.call(t, "GET", "/notifications?userId=admin", domain.RoleEmployee, "")
	if f := env.notifs.lastParams.Filters; f == nil || f.UserID == nil || *f.UserID != "employee" {
		t.Errorf("employee filter not forced to self: %+v", f)
	}
	// * The mobile client passes its own userId explicitly; that must keep working
	env.call(t, "GET", "/notifications?userId=employee", domain.RoleEmployee, "")
	if f := env.notifs.lastParams.Filters; f == nil || f.UserID == nil || *f.UserID != "employee" {
		t.Errorf("own userId filter broken: %+v", f)
	}
	// * Admin may filter by any user
	env.call(t, "GET", "/notifications?userId=employee", domain.RoleAdmin, "")
	if f := env.notifs.lastParams.Filters; f == nil || f.UserID == nil || *f.UserID != "employee" {
		t.Errorf("admin filter overridden: %+v", f)
	}

	// * Another user's notification by ID is hidden
	if got := env.call(t, "GET", "/notifications/n1", domain.RoleEmployee, ""); got != 404 {
		t.Errorf("foreign notification: got %d, want 404", got)
	}
	if got := env.call(t, "GET", "/notifications/n1", domain.RoleAdmin, ""); got != 200 {
		t.Errorf("own/admin notification: got %d, want 200", got)
	}

	// * Existence check must not reveal other users' notification IDs
	req := httptest.NewRequest("GET", "/notifications/check/n1", nil)
	req.Header.Set("Authorization", "Bearer "+env.tokens[domain.RoleEmployee])
	res, err := env.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(body), `"exists":false`) {
		t.Errorf("foreign notification existence leaked: %s", body)
	}
}
