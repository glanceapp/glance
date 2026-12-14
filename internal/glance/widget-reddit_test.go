package glance

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type stubRoundTripper func(*http.Request) (*http.Response, error)

func (fn stubRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func stubResponse(status int, contentType, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{contentType}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// A widget configured with a proxy has to solve the guest token challenge through that proxy as
// well. The default client is blocked here, which is exactly what happens on a server whose own
// address Reddit refuses, so a token request that bypasses the proxy makes the widget fail.
func TestRedditWidgetFetchesGuestTokenThroughProxy(t *testing.T) {
	proxyCalls := 0
	proxyClient := &http.Client{Transport: stubRoundTripper(func(request *http.Request) (*http.Response, error) {
		proxyCalls++

		switch {
		case request.URL.Host == "www.reddit.com" && request.URL.RawQuery == "":
			return stubResponse(http.StatusOK, "text/html",
				`<script>await(async e => e + e)("8f3a")</script><input name="jsc_token" value="challenge">`), nil
		case request.URL.Host == "www.reddit.com":
			response := stubResponse(http.StatusOK, "text/html", "ok")
			response.Header.Add("Set-Cookie", "token_v2=guest-token; Path=/")
			return response, nil
		case request.URL.Host == "oauth.reddit.com":
			return stubResponse(http.StatusOK, "application/json",
				`{"data":{"children":[{"data":{"id":"abc","title":"A post","permalink":"/r/golang/comments/abc/a_post","created":1765000000}}]}}`), nil
		}

		return nil, fmt.Errorf("unexpected request to %s", request.URL)
	})}

	defaultCalls := 0
	defaultClient := &http.Client{Transport: stubRoundTripper(func(request *http.Request) (*http.Response, error) {
		defaultCalls++
		return stubResponse(http.StatusInternalServerError, "text/html", "blocked"), nil
	})}

	originalClient := redditHTTPClient
	redditHTTPClient = defaultClient
	t.Cleanup(func() { redditHTTPClient = originalClient })

	widget := &redditWidget{Subreddit: "golang"}
	if err := widget.initialize(); err != nil {
		t.Fatalf("initializing the widget failed: %v", err)
	}
	widget.Proxy.client = proxyClient

	posts, err := widget.fetchSubredditPosts()
	if err != nil {
		t.Fatalf("fetching posts through the proxy failed: %v", err)
	}

	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}

	if defaultCalls != 0 {
		t.Fatalf("the guest token flow used the default client %d times", defaultCalls)
	}

	if proxyCalls != 3 {
		t.Fatalf("expected 3 requests through the proxy, got %d", proxyCalls)
	}
}
