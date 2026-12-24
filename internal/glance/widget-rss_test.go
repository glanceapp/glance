package glance

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRSSRelativeImageURLs(t *testing.T) {
	const itemImage = `<media:thumbnail url="%s" />`
	const channelImage = `<image><url>%s</url></image>`

	tests := []struct {
		name     string
		feedLink string
		element  string
		imageURL string
		prefix   string
		want     string // {feed} is replaced with the origin of the feed's URL
	}{
		{"absolute", "https://example.com/blog/news", itemImage, "https://cdn.example.com/a.png", "", "https://cdn.example.com/a.png"},
		{"protocol-relative", "https://example.com/blog/news", itemImage, "//cdn.example.com/a.png", "", "https://cdn.example.com/a.png"},
		{"root-relative", "https://example.com/blog/news", itemImage, "/img/a.png", "", "https://example.com/img/a.png"},
		{"protocol-relative channel image", "https://example.com/blog/news", channelImage, "//cdn.example.com/a.png", "", "https://cdn.example.com/a.png"},
		{"root-relative channel image", "https://example.com/blog/news", channelImage, "/img/a.png", "", "https://example.com/img/a.png"},
		{"no feed link", "", itemImage, "/img/a.png", "", "{feed}/img/a.png"},
		{"relative feed link", "/blog", itemImage, "/img/a.png", "", "{feed}/img/a.png"},
		{"invalid feed link", "https://exa mple.com", itemImage, "/img/a.png", "", "{feed}/img/a.png"},
		{"root-relative with prefix", "https://example.com/blog/news", itemImage, "/img/a.png", "https://example.org/files/", "https://example.org/files/img/a.png"},
		{"protocol-relative with prefix", "http://example.com/blog/news", itemImage, "//cdn.example.com/a.png", "https:", "https://cdn.example.com/a.png"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var channel, item string
				if tt.element == channelImage {
					channel = fmt.Sprintf(tt.element, tt.imageURL)
				} else {
					item = fmt.Sprintf(tt.element, tt.imageURL)
				}

				fmt.Fprintf(w, `<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/"><channel>
					<link>%s</link>%s<item><title>Post</title>%s</item>
				</channel></rss>`, tt.feedLink, channel, item)
			}))
			defer server.Close()

			widget := &rssWidget{}
			if err := widget.initialize(); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			items, err := widget.fetchItemsFromFeedTask(rssFeedRequest{
				URL:                 server.URL + "/rss/feed.xml",
				ThumbnailLinkPrefix: tt.prefix,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(items) != 1 {
				t.Fatalf("got %d items, want 1", len(items))
			}

			want := strings.Replace(tt.want, "{feed}", server.URL, 1)
			if got := items[0].ImageURL; got != want {
				t.Errorf("image URL = %q, want %q", got, want)
			}
		})
	}
}
