package glance

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGithubPrereleasesSkipDrafts(t *testing.T) {
	const draft = `{"tag_name": "v3.0.0", "draft": true, "published_at": null}`
	const prerelease = `{"tag_name": "v2.0.0-rc.1", "draft": false, "published_at": "2026-12-01T10:00:00Z"}`
	const release = `{"tag_name": "v1.0.0", "draft": false, "published_at": "2026-11-01T10:00:00Z"}`

	tests := []struct {
		name     string
		response string
		want     string
	}{
		{"no drafts", "[" + prerelease + "," + release + "]", "v2.0.0-rc.1"},
		{"draft first", "[" + draft + "," + prerelease + "," + release + "]", "v2.0.0-rc.1"},
		{"only drafts", "[" + draft + "]", ""},
		{"no releases", "[]", ""},
	}

	transport := defaultHTTPClient.Transport
	t.Cleanup(func() { defaultHTTPClient.Transport = transport })

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaultHTTPClient.Transport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tt.response))}, nil
			})

			release, err := fetchLatestGithubRelease(&releaseRequest{Repository: "owner/repo", IncludePreleases: true})
			if tt.want == "" {
				if err == nil {
					t.Fatalf("got release %q, want an error", release.Version)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if release.Version != tt.want {
				t.Errorf("version = %q, want %q", release.Version, tt.want)
			}
		})
	}
}
