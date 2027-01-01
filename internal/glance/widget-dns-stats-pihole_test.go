package glance

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchPiholeStatsHistoryLength(t *testing.T) {
	tests := []struct {
		name       string
		dataPoints int
		want       [dnsStatsBars]int
	}{
		{"24 hours", 145, [dnsStatsBars]int{180, 180, 180, 180, 180, 180, 180, 180}},
		{"exactly 144 data points", 144, [dnsStatsBars]int{180, 180, 180, 180, 180, 180, 180, 180}},
		{"4 hours", 25, [dnsStatsBars]int{0, 0, 0, 0, 0, 0, 70, 180}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := strings.TrimSuffix(strings.Repeat(`{"timestamp": 1, "total": 10, "blocked": 5},`, tt.dataPoints), ",")

			mux := http.NewServeMux()
			mux.HandleFunc("/api/stats/summary", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, `{"queries": {"total": 1450, "blocked": 725, "percent_blocked": 50}}`)
			})
			mux.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"history": [%s]}`, history)
			})
			server := httptest.NewServer(mux)
			defer server.Close()

			stats, _, err := fetchPiholeStats(server.URL, false, "", "", true, false)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			for i, want := range tt.want {
				if got := stats.Series[i].Queries; got != want {
					t.Errorf("bar %d has %d queries, want %d", i, got, want)
				}
				if got := stats.Series[i].Blocked; got != want/2 {
					t.Errorf("bar %d has %d blocked queries, want %d", i, got, want/2)
				}
			}
		})
	}
}
