package glance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtensionWidgetKeepsContentOnError(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(extensionHeaderContentType, "html")
		w.WriteHeader(status)
		if status == http.StatusOK {
			w.Write([]byte("<p>All 12 jobs healthy</p>"))
		} else {
			w.Write([]byte("Internal Server Error: database unreachable"))
		}
	}))
	closed := false
	defer func() {
		if !closed {
			server.Close()
		}
	}()

	widget := &extensionWidget{URL: server.URL, AllowHtml: true}
	if err := widget.initialize(); err != nil {
		t.Fatal(err)
	}

	widget.update(context.Background())
	if !strings.Contains(string(widget.Render()), "All 12 jobs healthy") {
		t.Fatalf("initial render missing content: %s", widget.Render())
	}

	// HTTP 500 must be treated as an error, keeping the stale content.
	status = http.StatusInternalServerError
	widget.update(context.Background())
	if widget.Error == nil {
		t.Error("expected Error to be set after HTTP 500")
	}
	if got := string(widget.Render()); !strings.Contains(got, "All 12 jobs healthy") || strings.Contains(got, "database unreachable") {
		t.Errorf("stale content not preserved after HTTP 500: %s", got)
	}

	// Transport error must also keep the stale content.
	server.Close()
	closed = true
	widget.update(context.Background())
	if widget.Error == nil {
		t.Error("expected Error to be set after transport error")
	}
	if got := string(widget.Render()); !strings.Contains(got, "All 12 jobs healthy") {
		t.Errorf("stale content not preserved after transport error: %s", got)
	}
}

func TestExtensionWidgetFirstLoadHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("boom"))
	}))
	defer server.Close()

	widget := &extensionWidget{URL: server.URL, AllowHtml: true}
	if err := widget.initialize(); err != nil {
		t.Fatal(err)
	}

	widget.update(context.Background())
	if widget.Error == nil {
		t.Error("expected Error to be set on first-load HTTP 500")
	}
	if widget.ContentAvailable {
		t.Error("ContentAvailable should stay false when the first load fails")
	}
	if strings.Contains(string(widget.Render()), "boom") {
		t.Errorf("error body rendered as content: %s", widget.Render())
	}
}
