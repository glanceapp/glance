package glance

import "testing"

func TestTitleToSlug(t *testing.T) {
	// The slug becomes the single path segment of the page routes (GET /{page}
	// and GET /api/pages/{page}/content), so URL separators left in the slug
	// make the page unreachable.
	tests := []struct {
		name  string
		title string
		want  string
	}{
		{"spaces", "RSS Feeds", "rss-feeds"},
		{"repeated spaces", "RSS   Feeds", "rss-feeds"},
		{"path separator", "RSS / Feeds", "rss-feeds"},
		{"backslash", `Media\Music`, "media-music"},
		{"query separator", "FAQ?", "faq"},
		{"fragment separator", "Week #2", "week-2"},
		{"percent", "100% Uptime", "100-uptime"},
		{"leading and trailing separators", "/ Homelab /", "homelab"},
		{"dots preserved", "Homelab 2.0", "homelab-2.0"},
		{"apostrophes preserved", "Bob's Setup", "bob's-setup"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := titleToSlug(tt.title); got != tt.want {
				t.Errorf("titleToSlug(%q) = %q, want %q", tt.title, got, tt.want)
			}
		})
	}
}

func TestSVGPolylineCoordsFromYValues(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		want   string
	}{
		{"empty", nil, ""},
		{"single value", []float64{10}, ""},
		{"increasing", []float64{10, 20, 30}, "0.00,49.00 50.00,25.00 100.00,1.00"},
		{"decreasing", []float64{30, 20, 10}, "0.00,1.00 50.00,25.00 100.00,49.00"},
		{"flat positive", []float64{42, 42, 42}, "0.00,25.00 50.00,25.00 100.00,25.00"},
		{"flat zero", []float64{0, 0}, "0.00,25.00 100.00,25.00"},
		{"flat negative", []float64{-5, -5}, "0.00,25.00 100.00,25.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := svgPolylineCoordsFromYValues(100, 50, tt.values); got != tt.want {
				t.Errorf("svgPolylineCoordsFromYValues() = %q, want %q", got, tt.want)
			}
		})
	}
}
