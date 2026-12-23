package glance

import "testing"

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
