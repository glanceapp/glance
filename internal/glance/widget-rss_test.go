package glance

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRSSItemLinkResolution(t *testing.T) {
	tests := []struct {
		name     string
		feedLink string
		itemLink string
		want     string
	}{
		{"absolute item link", "/blog/", "https://example.com/post", "https://example.com/post"},
		{"root relative item link", "/blog/", "/posts/hello.html", "/posts/hello.html"},
		{"relative item link keeps feed link path", "/blog/", "posts/hello.html", "/blog/posts/hello.html"},
		{"feed link of / falls back to feed url", "", "/2025/", "/2025/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var feedLink string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `<rss version="2.0"><channel><title>Feed</title><link>%s</link>
<item><title>Post</title><link>%s</link></item></channel></rss>`, feedLink, tt.itemLink)
			}))
			defer server.Close()

			want := tt.want
			if tt.feedLink == "" {
				feedLink = "/"
			} else {
				feedLink = server.URL + tt.feedLink
			}
			if want[0] == '/' {
				want = server.URL + want
			}

			widget := &rssWidget{cachedFeeds: make(map[string]*cachedRSSFeed)}
			items, err := widget.fetchItemsFromFeedTask(rssFeedRequest{URL: server.URL + "/blog/feed.xml"})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(items) != 1 {
				t.Fatalf("got %d items, want 1", len(items))
			}

			if items[0].Link != want {
				t.Errorf("link = %q, want %q", items[0].Link, want)
			}
		})
	}
}
