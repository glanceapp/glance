package glance

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type redditTransport func(*http.Request) (*http.Response, error)

func (f redditTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRedditGuestTokenProxy(t *testing.T) {
	direct := redditHTTPClient
	t.Cleanup(func() {
		redditHTTPClient = direct
		clear(redditGuestTokens)
	})
	redditHTTPClient = &http.Client{Transport: redditTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected direct request")
		return nil, nil
	})}

	for _, tc := range []struct{ config, token, want string }{
		{"http://a", "a", "challenge solve listing"},
		{"http://b", "b", "challenge solve listing"},
		{"url: http://a", "a", "listing"},
	} {
		var widget redditWidget
		if err := yaml.Unmarshal([]byte(tc.config), &widget.Proxy); err != nil {
			t.Fatal(err)
		}
		var calls []string
		widget.Proxy.client.Transport = redditTransport(func(r *http.Request) (*http.Response, error) {
			h := make(http.Header)
			var body string
			switch {
			case r.URL.Host == "oauth.reddit.com":
				calls = append(calls, "listing")
				if got := r.Header.Get("Authorization"); got != "Bearer "+tc.token {
					t.Errorf("got %q for %s", got, tc.config)
				}
				body = `{"data":{"children":[{"data":{}}]}}`
			case r.URL.Query().Has("solution"):
				calls = append(calls, "solve")
				h.Set("Set-Cookie", "token_v2="+tc.token)
			default:
				calls = append(calls, "challenge")
				body = `await(async e=>e+e)("abc") <input name="jsc_token" value="xyz">`
			}
			return &http.Response{StatusCode: 200, Header: h, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		if _, err := widget.fetchSubredditPosts(); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(calls, " "); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.config, got, tc.want)
		}
	}
}
