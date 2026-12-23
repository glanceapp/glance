package glance

import (
	"strings"
	"testing"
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
