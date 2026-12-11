package maintenance_record

import (
	"context"
	"errors"
	"testing"

	"github.com/Rizz404/inventory-api/domain"
)

type fakeAssets struct{ AssetService }

func (fakeAssets) CheckAssetExists(ctx context.Context, id string) (bool, error) { return true, nil }

type fakeUsers struct{ UserService }

func (fakeUsers) CheckUserExists(ctx context.Context, id string) (bool, error) {
	return id == "u1", nil
}

type fakeSchedules struct{}

func (fakeSchedules) GetMaintenanceScheduleById(ctx context.Context, id, lang string) (domain.MaintenanceScheduleResponse, error) {
	if id != "s1" {
		return domain.MaintenanceScheduleResponse{}, domain.ErrNotFound("maintenance_schedule")
	}
	return domain.MaintenanceScheduleResponse{ID: "s1", AssetID: "a1"}, nil
}

type fakeRepo struct {
	Repository
	created int
}

func (f *fakeRepo) CreateRecord(ctx context.Context, r *domain.MaintenanceRecord) (domain.MaintenanceRecord, error) {
	f.created++
	return *r, nil
}

func code(err error) int {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return 0
}

func TestCreateRecordValidatesSchedule(t *testing.T) {
	repo := &fakeRepo{}
	svc := &Service{Repo: repo, AssetService: fakeAssets{}, UserService: fakeUsers{}, ScheduleService: fakeSchedules{}}
	ctx := context.Background()
	other, missing, ok := "s1", "nope", "s1"

	if _, err := svc.CreateMaintenanceRecord(ctx, &domain.CreateMaintenanceRecordPayload{AssetID: "a2", ScheduleID: &other, MaintenanceDate: "2026-12-01"}, "u1"); code(err) != 400 {
		t.Fatalf("schedule for other asset: want 400, got %v", err)
	}
	if _, err := svc.CreateMaintenanceRecord(ctx, &domain.CreateMaintenanceRecordPayload{AssetID: "a1", ScheduleID: &missing, MaintenanceDate: "2026-12-01"}, "u1"); code(err) != 404 {
		t.Fatalf("missing schedule: want 404, got %v", err)
	}
	if _, err := svc.CreateMaintenanceRecord(ctx, &domain.CreateMaintenanceRecordPayload{AssetID: "a1", ScheduleID: &ok, MaintenanceDate: "2026-12-01"}, "u1"); err != nil {
		t.Fatalf("valid schedule: %v", err)
	}
	if repo.created != 1 {
		t.Fatalf("want 1 record created, got %d", repo.created)
	}
}

func TestIsFailedResult(t *testing.T) {
	if !isFailedResult(domain.ResultFailed) || isFailedResult(domain.ResultSuccess) || isFailedResult(domain.ResultPartial) {
		t.Fatal("only Failed should be treated as failure")
	}
}
