package glance

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const rssTestFeedWithoutItemLinks = `<rss version="2.0"><channel><title>Notes</title>
<item><title>Note 1</title><guid isPermaLink="false">note-1</guid></item>
<item><title>Note 2</title><guid isPermaLink="false">note-2</guid></item>
<item><title>Note 3</title><guid isPermaLink="false">note-3</guid></item>
</channel></rss>`

const rssTestFeedWithSharedItemLink = `<rss version="2.0"><channel><title>Changelog</title>
<item><title>v1.0.2</title><link>https://example.com/changelog</link></item>
<item><title>v1.0.1</title><link>https://example.com/changelog</link></item>
<item><title>v1.0.0</title><link>https://example.com/changelog</link></item>
</channel></rss>`

const rssTestFeedA = `<rss version="2.0"><channel><title>A</title>
<item><title>Shared</title><link>https://example.com/shared</link></item>
<item><title>Only in A</title><link>https://example.com/a</link></item>
</channel></rss>`

const rssTestFeedB = `<rss version="2.0"><channel><title>B</title>
<item><title>Shared</title><link>https://example.com/shared</link></item>
<item><title>Only in B</title><link>https://example.com/b</link></item>
</channel></rss>`

func TestRSSFetchItemsFromFeedsDeduplication(t *testing.T) {
	feeds := map[string]string{
		"/no-links.xml":    rssTestFeedWithoutItemLinks,
		"/shared-link.xml": rssTestFeedWithSharedItemLink,
		"/a.xml":           rssTestFeedA,
		"/b.xml":           rssTestFeedB,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		feed, ok := feeds[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write([]byte(feed))
	}))
	defer server.Close()

	tests := []struct {
		name   string
		paths  []string
		titles []string
	}{
		{"items without links", []string{"/no-links.xml"}, []string{"Note 1", "Note 2", "Note 3"}},
		{"items sharing one link", []string{"/shared-link.xml"}, []string{"v1.0.2", "v1.0.1", "v1.0.0"}},
		{"same link across feeds", []string{"/a.xml", "/b.xml"}, []string{"Shared", "Only in A", "Only in B"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			widget := &rssWidget{cachedFeeds: make(map[string]*cachedRSSFeed)}
			for _, path := range tt.paths {
				widget.FeedRequests = append(widget.FeedRequests, rssFeedRequest{URL: server.URL + path})
			}

			items, err := widget.fetchItemsFromFeeds()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(items) != len(tt.titles) {
				t.Fatalf("got %d items, want %d: %+v", len(items), len(tt.titles), items)
			}

			for i, title := range tt.titles {
				if items[i].Title != title {
					t.Errorf("item %d title = %q, want %q", i, items[i].Title, title)
				}
			}
		})
	}
}
