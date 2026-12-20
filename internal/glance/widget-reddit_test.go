package glance

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type redditRecordingClient struct {
	requests []string
	handlers []func(*http.Request) *http.Response
}

func (c *redditRecordingClient) Do(request *http.Request) (*http.Response, error) {
	c.requests = append(c.requests, request.URL.String())
	index := len(c.requests) - 1
	if index >= len(c.handlers) {
		index = len(c.handlers) - 1
	}
	return c.handlers[index](request), nil
}

func redditResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

type redditTransport struct{ client *redditRecordingClient }

func (t redditTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return t.client.Do(request)
}

func TestRedditGuestTokenUsesConfiguredProxy(t *testing.T) {
	proxy := &redditRecordingClient{handlers: []func(*http.Request) *http.Response{
		func(*http.Request) *http.Response { return redditResponse(200, `{"access_token":"guest-token"}`) },
		func(*http.Request) *http.Response {
			return redditResponse(200, `{"data":{"children":[{"data":{"id":"1","title":"post",`+
				`"permalink":"/r/selfhosted/1","created":1700000000,"num_comments":3,"ups":7}}]}}`)
		},
	}}
	direct := &redditRecordingClient{handlers: []func(*http.Request) *http.Response{
		func(*http.Request) *http.Response { return redditResponse(403, "blocked") },
	}}

	originalClient := redditHTTPClient
	redditHTTPClient = &http.Client{Transport: redditTransport{client: direct}}
	t.Cleanup(func() { redditHTTPClient = originalClient })

	widget := &redditWidget{Subreddit: "selfhosted"}
	widget.Proxy.client = &http.Client{Transport: redditTransport{client: proxy}}

	if err := widget.initialize(); err != nil {
		t.Fatalf("initialize: %v", err)
	}
	if _, err := widget.fetchSubredditPosts(); err != nil {
		t.Fatalf("fetchSubredditPosts: %v", err)
	}
	if len(direct.requests) != 0 {
		t.Errorf("guest token requests bypassed the proxy: %v", direct.requests)
	}
	if len(proxy.requests) != 2 {
		t.Errorf("proxy saw %d requests, want 2: %v", len(proxy.requests), proxy.requests)
	}
}
