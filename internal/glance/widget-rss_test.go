package glance

import (
	"strings"
	"testing"
)

func TestSanitizeFeedDescriptionStripsTagsWithNamespacedOrNumericAttributes(t *testing.T) {
	tests := map[string]string{
		`<p xml:lang="en">Hello</p>`:                                  "Hello",
		`<span data-v-1a2b3c="">Hello</span> world`:                   "Hello world",
		`<div data_id="5"><b>Hello</b></div>`:                         "Hello",
		`<svg xmlns:xlink="http://www.w3.org/1999/xlink"></svg>Hello`: "Hello",
	}

	for input, expected := range tests {
		if got := sanitizeFeedDescription(input); got != expected {
			t.Errorf("sanitizeFeedDescription(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestShortenFeedDescriptionLenStripsTagCutByLengthLimit(t *testing.T) {
	imageTag := `<img width="1024" height="683" src="https://blog.example.com/old-town.jpg" ` +
		strings.Repeat(`data-srcset="https://blog.example.com/old-town-1024x683.jpg 1024w" `, 30) + `>`
	if len(imageTag) <= 1000 {
		t.Fatalf("test setup: image tag is %d chars, needs to exceed the 1000 char cut", len(imageTag))
	}

	description := imageTag + " We went for a walk through the old town."

	got := shortenFeedDescriptionLen(description, 200)
	if strings.Contains(got, "<img") || strings.Contains(got, "srcset") {
		t.Errorf("shortenFeedDescriptionLen leaked raw HTML: %q", got)
	}
	if !strings.Contains(got, "old town") {
		t.Errorf("shortenFeedDescriptionLen dropped the text: %q", got)
	}
}
