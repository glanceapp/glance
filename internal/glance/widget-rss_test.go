package glance

import (
	"bytes"
	"html/template"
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

func TestURLSrcAttr(t *testing.T) {
	tests := map[string]string{
		// parentheses are legal in URLs per RFC 3986 and must not be escaped,
		// since some image servers (e.g. thumbor) cannot handle their
		// percent-encoded form (https://github.com/glanceapp/glance/issues/219)
		"https://cf.geekdo-images.com/img(1).jpg":              `src="https://cf.geekdo-images.com/img(1).jpg"`,
		"https://example.com/image.png?width=(100)&quality=80": `src="https://example.com/image.png?width=(100)&amp;quality=80"`,
		"/relative/path(2).jpg":                                `src="/relative/path(2).jpg"`,
		// HTML metacharacters must still be escaped so the attribute cannot
		// be broken out of
		`https://example.com/x" onload="alert(1)`: `src="https://example.com/x&#34; onload=&#34;alert(1)"`,
		"https://example.com/a<b>'c":              `src="https://example.com/a&lt;b&gt;&#39;c"`,
		// unsafe schemes are defanged like html/template does
		"javascript:alert(1)":     `src="#ZgotmplZ"`,
		"JaVaScRiPt:alert(1)":     `src="#ZgotmplZ"`,
		"data:image/png;base64,x": `src="#ZgotmplZ"`,
		"vbscript:msgbox(1)":      `src="#ZgotmplZ"`,
		// safe schemes and scheme-relative URLs pass through
		"http://example.com/i(1).jpg":  `src="http://example.com/i(1).jpg"`,
		"HTTPS://example.com/i(1).jpg": `src="HTTPS://example.com/i(1).jpg"`,
		"mailto:a@b.c":                 `src="mailto:a@b.c"`,
		"//example.com/i(1).jpg":       `src="//example.com/i(1).jpg"`,
		// a colon in the path or query does not constitute a scheme
		"/path:with-colon/i(1).jpg":  `src="/path:with-colon/i(1).jpg"`,
		"https://example.com/?q=a:b": `src="https://example.com/?q=a:b"`,
	}

	for input, expected := range tests {
		if got := string(urlSrcAttr(input)); got != expected {
			t.Errorf("urlSrcAttr(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestRSSTemplatesDoNotEscapeParenthesesInImageURLs(t *testing.T) {
	templates := map[string]*template.Template{
		"rss-detailed-list.html":      rssWidgetDetailedListTemplate,
		"rss-horizontal-cards.html":   rssWidgetHorizontalCardsTemplate,
		"rss-horizontal-cards-2.html": rssWidgetHorizontalCards2Template,
	}

	const imageURL = "https://cf.geekdo-images.com/thumb/img(abc).jpg"

	for name, tmpl := range templates {
		t.Run(name, func(t *testing.T) {
			widget := &rssWidget{
				Items: rssFeedItemList{
					{ImageURL: imageURL, Title: "t", Link: "https://example.com/"},
				},
			}
			widget.ContentAvailable = true

			var buf bytes.Buffer
			if err := tmpl.Execute(&buf, widget); err != nil {
				t.Fatalf("failed to execute template: %v", err)
			}

			output := buf.String()
			if strings.Contains(output, "%28") || strings.Contains(output, "%29") {
				t.Errorf("rendered output contains escaped parentheses: %s", output)
			}
			if !strings.Contains(output, `src="`+imageURL+`"`) {
				t.Errorf("rendered output does not contain unescaped image URL")
			}
		})
	}
}
