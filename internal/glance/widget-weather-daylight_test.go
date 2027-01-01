package glance

import (
	"testing"
	"time"
)

func TestDaylightColumns(t *testing.T) {
	tests := []struct {
		name        string
		sunrise     string
		sunset      string
		first, last int
	}{
		{"London in June", "2026-06-21 04:43", "2026-06-21 21:21", 2, 10},
		{"London in December", "2026-12-21 08:03", "2026-12-21 15:53", 4, 7},
		{"sunset just before midnight", "2026-06-10 03:06", "2026-06-10 23:48", 1, 11},
		{"Reykjavik in June, sunset after midnight", "2026-06-21 02:57", "2026-06-22 00:02", 1, 11},
		{"sunset after midnight on the last day of a month", "2026-06-30 03:07", "2026-07-01 00:01", 1, 11},
		{"Tromso in June, midnight sun", "2026-06-21 01:00", "2026-06-22 01:00", 0, 11},
		{"Tromso in December, no sunrise", "2026-12-21 00:00", "2026-12-21 00:00", 0, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sunrise, _ := time.Parse("2006-01-02 15:04", tt.sunrise)
			sunset, _ := time.Parse("2006-01-02 15:04", tt.sunset)

			first, last := daylightColumns(sunrise, sunset)
			if first != tt.first || last != tt.last {
				t.Errorf("got columns %d to %d, want %d to %d", first, last, tt.first, tt.last)
			}
		})
	}
}
