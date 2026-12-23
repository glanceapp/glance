package glance

import (
	"testing"
	"time"
)

func TestNewCalendarUsesCalendarYear(t *testing.T) {
	cal := newCalendar(time.Date(2027, time.January, 1, 12, 0, 0, 0, time.UTC), false)
	if cal.CurrentYear != 2027 {
		t.Errorf("expected year 2027, got %d", cal.CurrentYear)
	}

	cal = newCalendar(time.Date(2025, time.December, 29, 12, 0, 0, 0, time.UTC), false)
	if cal.CurrentYear != 2025 {
		t.Errorf("expected year 2025, got %d", cal.CurrentYear)
	}
}

