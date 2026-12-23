package glance

import (
	"slices"
	"testing"
)

// Pages are stored by slug, so a page whose slug is already taken must get a
// new one, or the earlier page can no longer be opened.
func TestNewApplicationGivesDuplicatePageSlugsASuffix(t *testing.T) {
	tests := []struct {
		name      string
		pages     string
		wantSlugs []string
	}{
		{
			name: "names that differ only in case",
			pages: `
  - name: Media
    columns:
      - size: full
  - name: media
    columns:
      - size: full`,
			wantSlugs: []string{"media", "media-2"},
		},
		{
			name: "slug matching the slug of another page's name",
			pages: `
  - name: Home
    columns:
      - size: full
  - name: Other
    slug: home
    columns:
      - size: full`,
			wantSlugs: []string{"home", "home-2"},
		},
		{
			name: "suffix already taken",
			pages: `
  - name: Media
    columns:
      - size: full
  - name: Media 2
    columns:
      - size: full
  - name: media
    columns:
      - size: full`,
			wantSlugs: []string{"media", "media-2", "media-3"},
		},
		{
			name: "unique slugs",
			pages: `
  - name: Home
    columns:
      - size: full
  - name: Media
    columns:
      - size: full`,
			wantSlugs: []string{"home", "media"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := newConfigFromYAML([]byte("pages:" + tt.pages))
			if err != nil {
				t.Fatalf("parsing config: %v", err)
			}

			app, err := newApplication(config)
			if err != nil {
				t.Fatalf("newApplication() error = %v", err)
			}

			var gotSlugs []string
			for i := range config.Pages {
				page := &config.Pages[i]
				gotSlugs = append(gotSlugs, page.Slug)

				if app.slugToPage[page.Slug] != page {
					t.Errorf("slug %q does not open page %q", page.Slug, page.Title)
				}
			}

			if !slices.Equal(gotSlugs, tt.wantSlugs) {
				t.Errorf("slugs = %q, want %q", gotSlugs, tt.wantSlugs)
			}
		})
	}
}
