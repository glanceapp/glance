package glance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtensionWidgetTitleRefresh(t *testing.T) {
	type titles struct{ title, url string }

	first := titles{"0 alerts", "https://example.com/0"}
	second := titles{"4 alerts", "https://example.com/4"}

	for _, tc := range []struct {
		name       string
		configured titles
		second     titles
		want       titles
	}{
		{"follows the headers", titles{}, second, second},
		{"uses the defaults when the headers are gone", titles{}, titles{}, titles{title: extensionWidgetDefaultTitle}},
		{"keeps the configured title", titles{title: "Mine"}, second, titles{"Mine", second.url}},
		{"keeps a configured title equal to the default", titles{title: "Extension"}, second, titles{"Extension", second.url}},
		{"keeps the configured title URL", titles{url: "https://example.com/mine"}, second, titles{second.title, "https://example.com/mine"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := first
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if response.title != "" {
					w.Header().Set(extensionHeaderTitle, response.title)
				}
				if response.url != "" {
					w.Header().Set(extensionHeaderTitleURL, response.url)
				}
			}))
			defer server.Close()

			widget := &extensionWidget{URL: server.URL}
			widget.Title = tc.configured.title
			widget.TitleURL = tc.configured.url
			if err := widget.initialize(); err != nil {
				t.Fatal(err)
			}

			widget.update(context.Background())
			response = tc.second
			widget.update(context.Background())

			if got := (titles{widget.Title, widget.TitleURL}); got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
			if !strings.Contains(string(widget.Render()), tc.want.title) {
				t.Errorf("rendered widget does not contain %q", tc.want.title)
			}

			server.Close()
			widget.update(context.Background())

			if got := (titles{widget.Title, widget.TitleURL}); got != tc.want {
				t.Errorf("after a failed request: got %+v, want %+v", got, tc.want)
			}
		})
	}
}
