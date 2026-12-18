package glance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestMonitorShowFailingOnly(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	var widget monitorWidget
	if err := yaml.Unmarshal([]byte("show-failing-only: true\nsites:\n  - title: Example\n    url: "+server.URL), &widget); err != nil {
		t.Fatal(err)
	}
	if err := widget.initialize(); err != nil {
		t.Fatal(err)
	}

	widget.update(context.Background())
	if html := string(widget.Render()); !strings.Contains(html, "Example") {
		t.Error("expected the unlisted 204 response to appear in the failure list")
	}

	widget.Sites[0].AltStatusCodes = []int{http.StatusNoContent}
	widget.update(context.Background())
	if html := string(widget.Render()); !strings.Contains(html, "All sites are online") {
		t.Error("expected an accepted 204 response to clear the failure list")
	}
}
