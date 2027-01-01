package glance

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestRedditRequestURLTopPeriod(t *testing.T) {
	getLoidCookie := getRedditLoidCookie
	getRedditLoidCookie = func() (string, error) { return "loid", nil }
	t.Cleanup(func() { getRedditLoidCookie = getLoidCookie })

	tests := []struct {
		name   string
		sortBy string
		search string
		path   string
		period string
	}{
		{"listing sorted by top", "top", "", "/r/selfhosted/top.json", "week"},
		{"listing sorted by new", "new", "", "/r/selfhosted/new.json", ""},
		{"search sorted by top", "top", "glance", "/search.json", "week"},
		{"search sorted by new", "new", "glance", "/search.json", ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var requested *url.URL

			widget := &redditWidget{Subreddit: "selfhosted", SortBy: test.sortBy, TopPeriod: "week", Search: test.search}
			widget.Proxy.client = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				requested = r.URL
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"data":{"children":[{"data":{"title":"post"}}]}}`)),
				}, nil
			})}

			if err := widget.initialize(); err != nil {
				t.Fatal(err)
			}

			if _, err := widget.fetchSubredditPosts(); err != nil {
				t.Fatal(err)
			}

			if requested.Path != test.path {
				t.Errorf("expected path %q, got %q", test.path, requested.Path)
			}

			if period := requested.Query().Get("t"); period != test.period {
				t.Errorf("expected period %q, got %q in %s", test.period, period, requested)
			}
		})
	}
}
