package glance

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestChangeDetectionInstanceURLTrailingSlash(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/changes/api/v1/watch":
			w.Write([]byte(`{"abc": {}}`))
		case "/changes/api/v1/watch/abc":
			w.Write([]byte(`{"url": "https://example.com", "last_changed": 100}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	for _, suffix := range []string{"", "/", "//"} {
		var widget changeDetectionWidget
		if err := yaml.Unmarshal([]byte("instance-url: "+server.URL+"/changes"+suffix), &widget); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := widget.initialize(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		widget.update(context.Background())

		if widget.Error != nil {
			t.Fatalf("suffix %q: unexpected error: %v", suffix, widget.Error)
		}

		if len(widget.ChangeDetections) != 1 {
			t.Fatalf("suffix %q: got %d watches, want 1", suffix, len(widget.ChangeDetections))
		}

		want := server.URL + "/changes/diff/abc?from_version=99"
		if got := widget.ChangeDetections[0].DiffURL; got != want {
			t.Errorf("suffix %q: diff URL = %q, want %q", suffix, got, want)
		}
	}
}

func TestChangeDetectionRefreshesWatchListWhenWatchesNotConfigured(t *testing.T) {
	currentWatch := "old"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/watch":
			w.Write([]byte(`{"` + currentWatch + `": {}}`))
		case "/api/v1/watch/" + currentWatch:
			w.Write([]byte(`{"title": "` + currentWatch + `", "last_changed": 100}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	widget := changeDetectionWidget{InstanceURL: server.URL}
	if err := widget.initialize(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, watch := range []string{"old", "new"} {
		currentWatch = watch
		widget.update(context.Background())

		if widget.Error != nil {
			t.Fatalf("watch %q: unexpected error: %v", watch, widget.Error)
		}

		if len(widget.ChangeDetections) != 1 || widget.ChangeDetections[0].Title != watch {
			t.Fatalf("got watches %+v, want only %q", widget.ChangeDetections, watch)
		}
	}
}
