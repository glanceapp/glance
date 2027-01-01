package glance

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestFetchAdguardStatsTimeUnits(t *testing.T) {
	series := strings.TrimSuffix(strings.Repeat("10,", 24), ",")

	tests := []struct {
		name      string
		timeUnits string
		wantGraph bool
	}{
		{"hours", "hours", true},
		{"days", "days", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{
					"time_units": %q,
					"num_dns_queries": 240,
					"num_blocked_filtering": 24,
					"dns_queries": [%s],
					"blocked_filtering": [%s]
				}`, tt.timeUnits, series, series)
			}))
			defer server.Close()

			stats, err := fetchAdguardStats(server.URL, false, "", "", false)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if stats.TotalQueries != 240 {
				t.Errorf("TotalQueries = %d, want 240", stats.TotalQueries)
			}

			hasGraph := stats.Series[0].Queries > 0
			if hasGraph != tt.wantGraph {
				t.Errorf("graph data present = %v, want %v", hasGraph, tt.wantGraph)
			}
		})
	}
}

func TestPihole5TopBlockedDomainsOrder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{
			"dns_queries_today": 50000,
			"ads_blocked_today": 10000,
			"top_ads": {
				"a.example": 210, "b.example": 220, "c.example": 230, "d.example": 240, "e.example": 250,
				"f.example": 260, "g.example": 270, "h.example": 280, "i.example": 290, "j.example": 290
			}
		}`))
	}))
	defer server.Close()

	expected := []string{"i.example", "j.example", "h.example", "g.example", "f.example"}

	// The domains come from a map, so check that the order doesn't change between updates
	for range 20 {
		stats, err := fetchPihole5Stats(server.URL, false, "token", true)
		if err != nil {
			t.Fatal(err)
		}

		domains := make([]string, 0, len(stats.TopBlockedDomains))
		for _, domain := range stats.TopBlockedDomains {
			domains = append(domains, domain.Domain)
		}

		if !slices.Equal(domains, expected) {
			t.Fatalf("expected %v, got %v", expected, domains)
		}
	}
}
