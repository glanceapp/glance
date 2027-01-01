package glance

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

// fakeHackerNews serves a list of 100 post IDs and a post for each of them.
func fakeHackerNews() roundTripperFunc {
	return func(r *http.Request) (*http.Response, error) {
		var response string
		if id, ok := strings.CutPrefix(r.URL.Path, "/v0/item/"); ok {
			response = fmt.Sprintf(`{"id": %s, "title": "Post"}`, strings.TrimSuffix(id, ".json"))
		} else {
			ids := make([]string, 100)
			for i := range ids {
				ids[i] = fmt.Sprint(i + 1)
			}
			response = "[" + strings.Join(ids, ",") + "]"
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(response)),
			Request:    r,
		}, nil
	}
}

func TestHackerNewsLimit(t *testing.T) {
	transport := defaultHTTPClient.Transport
	defaultHTTPClient.Transport = fakeHackerNews()
	t.Cleanup(func() { defaultHTTPClient.Transport = transport })

	for _, limit := range []int{15, 40, 60} {
		widget := hackerNewsWidget{Limit: limit}
		if err := widget.initialize(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		widget.update(context.Background())

		if widget.Error != nil {
			t.Fatalf("limit %d: unexpected error: %v", limit, widget.Error)
		}

		if len(widget.Posts) != limit {
			t.Errorf("limit %d: got %d posts", limit, len(widget.Posts))
		}
	}
}
