package asset

import (
	"testing"
	"time"
)

func TestWarrantyReminderDays(t *testing.T) {
	today := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	for days, want := range map[int]bool{30: true, 7: true, 1: true, 29: false, 15: false, 0: false} {
		due := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC).AddDate(0, 0, days)
		if got := isReminderDay(today, due, 30, 7, 1); got != want {
			t.Errorf("days=%d got %v want %v", days, got, want)
		}
	}
}
