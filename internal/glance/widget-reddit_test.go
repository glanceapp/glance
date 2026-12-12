package glance

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeRedditClient simulates the www.reddit.com JS challenge endpoint:
// a GET without a solution returns the challenge page, and a GET with a
// solution parameter returns the token_v2 cookie.
type fakeRedditClient struct {
	token string
	err   error

	// blockCh, when non-nil, blocks every Do call until it is closed.
	blockCh chan struct{}
	// startedCh, when non-nil, is closed on the first Do call.
	startedCh chan struct{}

	attempts atomic.Int32

	mu        sync.Mutex
	signalled bool
}

func (c *fakeRedditClient) Do(req *http.Request) (*http.Response, error) {
	isSolve := req.URL.Query().Has("solution")
	if !isSolve {
		c.attempts.Add(1)
	}

	if c.startedCh != nil {
		c.mu.Lock()
		if !c.signalled {
			c.signalled = true
			close(c.startedCh)
		}
		c.mu.Unlock()
	}

	if c.blockCh != nil {
		<-c.blockCh
	}

	if c.err != nil {
		return nil, c.err
	}

	if isSolve {
		header := make(http.Header)
		header.Set("Set-Cookie", "token_v2="+c.token+"; Path=/; HttpOnly")
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     header,
			Body:       io.NopCloser(strings.NewReader("")),
		}, nil
	}

	body := `<script>await(async e=>e+e)("deadbeefc0ffee")</script>` +
		`<input type="hidden" name="jsc_token" value="jsc-token-value"/>`
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

func resetRedditGuestTokenCache(t *testing.T) {
	t.Helper()
	redditGuestTokenMu.Lock()
	redditGuestTokenCache = make(map[string]*redditGuestTokenCacheEntry)
	redditGuestTokenMu.Unlock()
}

func TestRedditGuestTokenCachePerProxyIsolationAndReuse(t *testing.T) {
	resetRedditGuestTokenCache(t)

	clientA := &fakeRedditClient{token: "token-a"}
	clientB := &fakeRedditClient{token: "token-b"}
	clientDirect := &fakeRedditClient{token: "token-direct"}

	token, err := getRedditGuestToken(clientA, "http://proxy-a:8080")
	if err != nil {
		t.Fatalf("unexpected error for proxy A: %v", err)
	}
	if token != "token-a" {
		t.Fatalf("expected token-a, got %q", token)
	}

	// Same key reuses the cached token without fetching again.
	token, err = getRedditGuestToken(clientA, "http://proxy-a:8080")
	if err != nil {
		t.Fatalf("unexpected error for proxy A cache hit: %v", err)
	}
	if token != "token-a" {
		t.Fatalf("expected cached token-a, got %q", token)
	}
	if got := clientA.attempts.Load(); got != 1 {
		t.Fatalf("expected 1 fetch attempt for proxy A, got %d", got)
	}

	// A different key fetches independently through its own client.
	token, err = getRedditGuestToken(clientB, "http://proxy-b:8080")
	if err != nil {
		t.Fatalf("unexpected error for proxy B: %v", err)
	}
	if token != "token-b" {
		t.Fatalf("expected token-b, got %q", token)
	}
	if got := clientB.attempts.Load(); got != 1 {
		t.Fatalf("expected 1 fetch attempt for proxy B, got %d", got)
	}

	// The direct (empty) key is isolated from both proxies.
	token, err = getRedditGuestToken(clientDirect, "")
	if err != nil {
		t.Fatalf("unexpected error for direct key: %v", err)
	}
	if token != "token-direct" {
		t.Fatalf("expected token-direct, got %q", token)
	}

	// Proxy A's cached token is unaffected by the other keys.
	token, err = getRedditGuestToken(clientA, "http://proxy-a:8080")
	if err != nil {
		t.Fatalf("unexpected error for proxy A after other keys: %v", err)
	}
	if token != "token-a" {
		t.Fatalf("expected token-a after other keys, got %q", token)
	}
	if got := clientA.attempts.Load(); got != 1 {
		t.Fatalf("expected proxy A attempts to stay at 1, got %d", got)
	}
}

func TestRedditGuestTokenConcurrentFailureCoalescing(t *testing.T) {
	resetRedditGuestTokenCache(t)

	started := make(chan struct{})
	release := make(chan struct{})
	client := &fakeRedditClient{
		err:       errors.New("proxy unreachable"),
		blockCh:   release,
		startedCh: started,
	}

	const callers = 8
	tokens := make([]string, callers)
	errs := make([]error, callers)

	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tokens[i], errs[i] = getRedditGuestToken(client, "http://broken-proxy:8080")
		}()
	}

	// Wait until the first fetch attempt is in flight, then give the
	// remaining callers time to join the same-key singleflight call
	// before releasing the failure.
	<-started
	time.Sleep(250 * time.Millisecond)
	close(release)
	wg.Wait()

	if got := client.attempts.Load(); got != 1 {
		t.Fatalf("expected concurrent failures on the same key to coalesce into 1 fetch attempt, got %d", got)
	}
	for i := range callers {
		if errs[i] == nil {
			t.Fatalf("caller %d: expected an error, got token %q", i, tokens[i])
		}
		if tokens[i] != "" {
			t.Fatalf("caller %d: expected empty token, got %q", i, tokens[i])
		}
	}
}

func TestRedditGuestTokenSlowKeyDoesNotBlockOtherKeys(t *testing.T) {
	resetRedditGuestTokenCache(t)

	slowStarted := make(chan struct{})
	slowRelease := make(chan struct{})
	slowClient := &fakeRedditClient{
		token:     "slow-token",
		blockCh:   slowRelease,
		startedCh: slowStarted,
	}
	fastClient := &fakeRedditClient{token: "fast-token"}

	type result struct {
		token string
		err   error
	}

	slowDone := make(chan result, 1)
	go func() {
		token, err := getRedditGuestToken(slowClient, "http://slow-proxy:8080")
		slowDone <- result{token, err}
	}()

	// Ensure the slow fetch is actually in flight (and blocked) before
	// issuing the fast request.
	<-slowStarted

	fastDone := make(chan result, 1)
	go func() {
		token, err := getRedditGuestToken(fastClient, "http://fast-proxy:8080")
		fastDone <- result{token, err}
	}()

	select {
	case res := <-fastDone:
		if res.err != nil {
			t.Fatalf("unexpected error for fast key: %v", res.err)
		}
		if res.token != "fast-token" {
			t.Fatalf("expected fast-token, got %q", res.token)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("request on a different key blocked behind the slow key")
	}

	close(slowRelease)

	select {
	case res := <-slowDone:
		if res.err != nil {
			t.Fatalf("unexpected error for slow key: %v", res.err)
		}
		if res.token != "slow-token" {
			t.Fatalf("expected slow-token, got %q", res.token)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("slow key did not complete after release")
	}
}
