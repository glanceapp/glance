package glance

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

func TestFetchPiholeSessionIDSendsPasswordUnchanged(t *testing.T) {
	for _, password := range []string{"simple", `quote"inside`, `back\slash`, `new\nline`, "<&>é"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Password string `json:"password"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("password %q: server got invalid JSON: %v", password, err)
			} else if body.Password != password {
				t.Errorf("password %q: server got %q", password, body.Password)
			}
			w.Write([]byte(`{"session": {"sid": "abc"}}`))
		}))

		if _, err := fetchPiholeSessionID(server.URL, defaultHTTPClient, password); err != nil {
			t.Errorf("password %q: unexpected error: %v", password, err)
		}
		server.Close()
	}
}
