package glance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMonitorErrorURL(t *testing.T) {
	const errorURL = "https://example.com/error"

	tests := []struct {
		name         string
		status       int // 0 means that the site is unreachable
		options      string
		wantErrorURL bool
	}{
		{"ok", http.StatusOK, "error-url: " + errorURL, false},
		{"client error", http.StatusNotFound, "error-url: " + errorURL, true},
		{"server error", http.StatusBadGateway, "error-url: " + errorURL, true},
		{"unreachable", 0, "error-url: " + errorURL, true},
		{"alt status code", http.StatusUnauthorized, "error-url: " + errorURL + ", alt-status-codes: [401]", false},
		{"no error-url", http.StatusBadGateway, "title: Example", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer server.Close()

			if tt.status == 0 {
				server.Close()
			}

			widget := &monitorWidget{}
			if err := yaml.Unmarshal([]byte("sites: [{url: '"+server.URL+"', "+tt.options+"}]"), widget); err != nil {
				t.Fatal(err)
			}

			widget.update(context.Background())

			want := ternary(tt.wantErrorURL, errorURL, server.URL)
			if got := widget.Sites[0].URL; got != want {
				t.Errorf("URL = %q, want %q", got, want)
			}
		})
	}
}

func TestMonitorShowFailingOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	var widget monitorWidget
	if err := yaml.Unmarshal([]byte("show-failing-only: true\nsites:\n  - title: Example\n    url: "+server.URL), &widget); err != nil {
		t.Fatal(err)
	}
	if err := widget.initialize(); err != nil {
		t.Fatal(err)
	}

	widget.update(context.Background())
	if html := string(widget.Render()); !strings.Contains(html, "Example") {
		t.Error("expected the unlisted 204 response to appear in the failure list")
	}

	widget.Sites[0].AltStatusCodes = []int{http.StatusNoContent}
	widget.update(context.Background())
	if html := string(widget.Render()); !strings.Contains(html, "All sites are online") {
		t.Error("expected an accepted 204 response to clear the failure list")
	}
}
