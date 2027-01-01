package glance

import (
	"strings"
	"testing"
)

func TestShortenFeedDescriptionLen(t *testing.T) {
	// WordPress adds the featured image with a srcset, which easily gets longer than 1000 characters
	image := `<img src="https://example.com/a.jpg" srcset="` + strings.Repeat("https://example.com/a-1024x683.jpg 1024w, ", 30) + `" />`

	tests := []struct {
		name        string
		description string
		expected    string
	}{
		{"short text", "<p>Some &amp; text</p>", "Some & text"},
		{"long text", "<p>" + strings.Repeat("a", 2000) + "</p>", strings.Repeat("a", 50) + "…"},
		{"text after a long tag", image + "<p>Some text</p>", "Some text"},
		{"long tag in the text", "<p>Some text" + image + " and more</p>", "Some text and more"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if result := shortenFeedDescriptionLen(test.description, 50); result != test.expected {
				t.Errorf("expected %q, got %q", test.expected, result)
			}
		})
	}
}
