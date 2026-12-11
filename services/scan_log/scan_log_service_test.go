package scan_log

import (
	"context"
	"testing"

	"github.com/Rizz404/inventory-api/domain"
)

type fakeRepo struct {
	Repository
	created []domain.ScanLog
}

func (f *fakeRepo) CreateScanLog(ctx context.Context, p *domain.ScanLog) (domain.ScanLog, error) {
	f.created = append(f.created, *p)
	return *p, nil
}

func (f *fakeRepo) BulkCreateScanLogs(ctx context.Context, logs []domain.ScanLog) ([]domain.ScanLog, error) {
	f.created = append(f.created, logs...)
	return logs, nil
}

func TestCreateScanLogCopiesFieldsAndNormalizesResult(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo)
	lat, lng := -6.2, 106.8
	_, err := svc.CreateScanLog(context.Background(), &domain.CreateScanLogPayload{
		ScannedValue: "X", ScanResult: "Invalid Id", ScanLocationLat: &lat, ScanLocationLng: &lng,
	}, "u1")
	if err != nil {
		t.Fatal(err)
	}
	got := repo.created[0]
	if got.ScanResult != domain.ScanResultInvalidID || got.ScanLocationLat == nil || *got.ScanLocationLat != lat || got.ScanLocationLng == nil || *got.ScanLocationLng != lng {
		t.Fatalf("unexpected scan log: %+v", got)
	}
}

func TestScanResultRejectsUnknown(t *testing.T) {
	svc := NewService(&fakeRepo{})
	for _, r := range []domain.ScanResultType{"", "bogus"} {
		_, err := svc.CreateScanLog(context.Background(), &domain.CreateScanLogPayload{ScanResult: r}, "u1")
		if appErr, ok := err.(*domain.AppError); !ok || appErr.Code != 400 {
			t.Fatalf("%q: want 400, got %v", r, err)
		}
	}
	_, err := svc.BulkCreateScanLogs(context.Background(), &domain.BulkCreateScanLogsPayload{
		ScanLogs: []domain.CreateScanLogPayload{{ScanResult: "asset not found"}, {ScanResult: "nope"}},
	}, "u1")
	if err == nil {
		t.Fatal("bulk with unknown result should fail")
	}
}
