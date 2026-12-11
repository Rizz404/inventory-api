package maintenance_schedule

import (
	"context"
	"testing"
	"time"

	"github.com/Rizz404/inventory-api/domain"
)

func TestAdvanceToFuture(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

	got, ok := advanceToFuture(start, 1, domain.IntervalWeeks, now)
	if !ok || !got.Equal(time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("weeks: got %v %v", got, ok)
	}

	// * a date equal to today (stored at midnight) is not future; must move to tomorrow
	got, ok = advanceToFuture(time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), 1, domain.IntervalDays, now)
	if !ok || !got.Equal(time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("days: got %v %v", got, ok)
	}

	// * Sub-day intervals on a date column used to stall (1000 minutes < 1 day) and re-alert daily forever
	tomorrow := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	for _, unit := range []domain.IntervalUnit{domain.IntervalMinutes, domain.IntervalHours} {
		got, ok = advanceToFuture(start.AddDate(-10, 0, 0), 1, unit, now)
		if !ok || !got.Equal(tomorrow) {
			t.Fatalf("%s: got %v %v, want %v", unit, got, ok, tomorrow)
		}
	}

	// * Cap still bounds pathological day-based gaps
	got, ok = advanceToFuture(start.AddDate(-100, 0, 0), 1, domain.IntervalDays, now)
	if ok || !got.After(start.AddDate(-100, 0, 0)) {
		t.Fatalf("cap: expected partial progress and ok=false, got %v %v", got, ok)
	}
}

func TestIsReminderDay(t *testing.T) {
	today := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	for days, want := range map[int]bool{7: true, 1: true, 6: false, 0: false, 2: false} {
		due := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC).AddDate(0, 0, days)
		if got := isReminderDay(today, due, 7, 1); got != want {
			t.Errorf("days=%d got %v want %v", days, got, want)
		}
	}
}

type fakeRepo struct {
	Repository
	overdue []domain.MaintenanceSchedule
	updated map[string]domain.UpdateMaintenanceSchedulePayload
}

func (f *fakeRepo) GetRecurringSchedulesToUpdate(ctx context.Context) ([]domain.MaintenanceSchedule, error) {
	return nil, nil
}

func (f *fakeRepo) GetOverdueSchedules(ctx context.Context) ([]domain.MaintenanceSchedule, error) {
	return f.overdue, nil
}

func (f *fakeRepo) UpdateSchedule(ctx context.Context, id string, p *domain.UpdateMaintenanceSchedulePayload) (domain.MaintenanceSchedule, error) {
	f.updated[id] = *p
	return domain.MaintenanceSchedule{}, nil
}

func (f *fakeRepo) UpdateLastExecutedDate(ctx context.Context, id string, d *time.Time) error {
	return nil
}

func TestAutoCompleteOnlyNonRecurring(t *testing.T) {
	repo := &fakeRepo{
		updated: map[string]domain.UpdateMaintenanceSchedulePayload{},
		overdue: []domain.MaintenanceSchedule{
			{ID: "a", AutoComplete: true},
			{ID: "b", AutoComplete: true, IsRecurring: true},
			{ID: "c"},
		},
	}
	NewCronService(repo, nil, nil).updateRecurringSchedules()
	if len(repo.updated) != 1 || repo.updated["a"].State == nil || *repo.updated["a"].State != domain.StateCompleted {
		t.Fatalf("unexpected updates: %+v", repo.updated)
	}
}
