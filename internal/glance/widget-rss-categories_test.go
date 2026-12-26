package glance

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestRSSCategoryLengthIsCountedInCharacters(t *testing.T) {
	const cyrillic = "Информационные технологии"
	limit := strings.Repeat("я", 30)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss version="2.0"><channel><title>Feed</title><item><title>Item</title><link>https://example.com/1</link>`)
		for _, category := range []string{"News", cyrillic, limit, limit + "я", strings.Repeat("a", 31)} {
			fmt.Fprintf(w, "<category>%s</category>", category)
		}
		fmt.Fprint(w, `</item></channel></rss>`)
	}))
	defer server.Close()

	widget := &rssWidget{Style: "detailed-list", FeedRequests: []rssFeedRequest{{URL: server.URL}}}
	if err := widget.initialize(); err != nil {
		t.Fatal(err)
	}

	items, err := widget.fetchItemsFromFeeds()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}

	want := []string{"News", cyrillic, limit}
	if !slices.Equal(items[0].Categories, want) {
		t.Errorf("categories = %q, want %q", items[0].Categories, want)
	}
}
