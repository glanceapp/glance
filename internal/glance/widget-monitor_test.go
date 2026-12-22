package glance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMonitorSitesRequireURL(t *testing.T) {
	tests := []struct {
		name    string
		site    string
		wantErr bool
	}{
		{"only a title", "title: Example", true},
		{"request options without a url", "{title: Example, timeout: 5s}", true},
		{"empty url", `{title: Example, url: ""}`, true},
		{"url", "{title: Example, url: https://example.com}", false},
		{"only a check-url", "{title: Example, check-url: https://example.com/health}", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := newConfigFromYAML([]byte(`
pages:
  - name: Home
    columns:
      - size: full
        widgets:
          - type: monitor
            sites:
              - {title: First, url: https://example.com}
              - ` + test.site))

			if !test.wantErr {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if err == nil || !strings.Contains(err.Error(), "site 2: URL is required") {
				t.Fatalf("error = %v, want it to report site 2 missing a URL", err)
			}
		})
	}
}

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
