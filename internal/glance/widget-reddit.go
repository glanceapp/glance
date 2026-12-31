package glance

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/andybalholm/cascadia"
	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/html"
)

var (
	redditWidgetHorizontalCardsTemplate = mustParseTemplate("reddit-horizontal-cards.html", "widget-base.html")
	redditWidgetVerticalCardsTemplate   = mustParseTemplate("reddit-vertical-cards.html", "widget-base.html")
)

var (
	redditChallengePattern = regexp.MustCompile(`await\(async \w+\s*=>\s*\w+\s*\+\s*\w+\)\("([^"]+)"\)`)
	redditTokenPattern     = regexp.MustCompile(`name="jsc_token"\s+value="([^"]+)"`)
)

var (
	redditPostsSelector     = cascadia.MustCompile("shreddit-post")
	redditFlairSelector     = cascadia.MustCompile("shreddit-post-flair")
	redditThumbnailSelector = cascadia.MustCompile("div[slot='thumbnail'] img")
)

var redditClients = make(map[string]redditClient)

type redditWidget struct {
	widgetBase          `yaml:",inline"`
	Posts               forumPostList     `yaml:"-"`
	Subreddit           string            `yaml:"subreddit"`
	Proxy               proxyOptionsField `yaml:"proxy"`
	Style               string            `yaml:"style"`
	ShowThumbnails      bool              `yaml:"show-thumbnails"`
	ShowFlairs          bool              `yaml:"show-flairs"`
	SortBy              string            `yaml:"sort-by"`
	TopPeriod           string            `yaml:"top-period"`
	Search              string            `yaml:"search"`
	ExtraSortBy         string            `yaml:"extra-sort-by"`
	CommentsURLTemplate string            `yaml:"comments-url-template"`
	Limit               int               `yaml:"limit"`
	CollapseAfter       int               `yaml:"collapse-after"`
	RequestURLTemplate  string            `yaml:"request-url-template"`
	client              redditClient      `yaml:"-"`
}

type redditClient struct {
	instance        requestDoer
	fetchGuestToken func() (string, error)
}

func (widget *redditWidget) initialize() error {
	if widget.Subreddit == "" {
		return errors.New("subreddit is required")
	}

	if widget.RequestURLTemplate != "" {
		return errors.New("request-url-template is no longer supported and has been removed, configure a proxy instead")
	}

	if widget.Limit <= 0 {
		widget.Limit = 15
	}

	if widget.CollapseAfter == 0 || widget.CollapseAfter < -1 {
		widget.CollapseAfter = 5
	}

	s := widget.SortBy
	if s != "hot" && s != "new" && s != "top" && s != "rising" && s != "best" {
		widget.SortBy = "hot"
	}

	p := widget.TopPeriod
	if p != "hour" && p != "day" && p != "week" && p != "month" && p != "year" && p != "all" {
		widget.TopPeriod = "day"
	}

	po := &widget.Proxy

	if po.Timeout == 0 {
		po.Timeout = durationField(5 * time.Second)
	}

	clientKey := fmt.Sprintf("%s|%t|%d", po.URL, po.AllowInsecure, po.Timeout)
	client, ok := redditClients[clientKey]
	if !ok {
		c, err := widget.newClient()
		if err != nil {
			return err
		}
		client = redditClient{
			instance:        c,
			fetchGuestToken: newRedditGuestTokenFetcher(c),
		}

		redditClients[clientKey] = client
	}

	widget.client = client

	widget.
		withTitle("r/" + widget.Subreddit).
		withTitleURL("https://www.reddit.com/r/" + widget.Subreddit + "/").
		withCacheDuration(30 * time.Minute)

	return nil
}

func (widget *redditWidget) update(ctx context.Context) {
	posts, err := widget.fetchSubredditPosts()
	if !widget.canContinueUpdateAfterHandlingErr(err) {
		return
	}

	if len(posts) > widget.Limit {
		posts = posts[:widget.Limit]
	}

	if widget.ExtraSortBy == "engagement" {
		posts.calculateEngagement()
		posts.sortByEngagement()
	}

	widget.Posts = posts
}

func (widget *redditWidget) Render() template.HTML {
	if widget.Style == "horizontal-cards" {
		return widget.renderTemplate(widget, redditWidgetHorizontalCardsTemplate)
	}

	if widget.Style == "vertical-cards" {
		return widget.renderTemplate(widget, redditWidgetVerticalCardsTemplate)
	}

	return widget.renderTemplate(widget, forumPostsTemplate)

}

func (widget *redditWidget) parseCustomCommentsURL(subreddit, postId, postPath string) string {
	template := strings.ReplaceAll(widget.CommentsURLTemplate, "{SUBREDDIT}", subreddit)
	template = strings.ReplaceAll(template, "{POST-ID}", postId)
	template = strings.ReplaceAll(template, "{POST-PATH}", strings.TrimLeft(postPath, "/"))

	return template
}

func (widget *redditWidget) fetchSubredditPosts() (forumPostList, error) {
	body, err := widget.fetchSubredditHTML()
	if err != nil {
		return nil, fmt.Errorf("fetching page HTML: %v", err)
	}

	posts, err := widget.extractPostsFromSubredditHTML(body)
	if err != nil {
		return nil, fmt.Errorf("extracting posts from HTML: %v", err)
	}

	return posts, nil
}

func (widget *redditWidget) fetchSubredditHTML() ([]byte, error) {
	token, err := widget.client.fetchGuestToken()
	if err != nil {
		return nil, fmt.Errorf("getting guest token: %v", err)
	}

	params := url.Values{}
	params.Set("name", widget.Subreddit)
	params.Set("feedViewType", "compactView")
	if widget.SortBy == "top" {
		params.Set("t", widget.TopPeriod)
	}

	var postsURL string
	if widget.Subreddit == "popular" {
		params.Set("sort", widget.SortBy)
		postsURL = fmt.Sprintf("https://www.reddit.com/svc/shreddit/feeds/popular-feed/?%s", params.Encode())
	} else {
		postsURL = fmt.Sprintf("https://www.reddit.com/svc/shreddit/community-more-posts/%s/?%s", widget.SortBy, params.Encode())
	}

	request, err := http.NewRequest("GET", postsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	request.Header.Set("User-Agent", getBrowserUserAgentHeader())
	request.Header.Set("Authorization", "Bearer "+token)

	response, err := widget.client.instance.Do(request)
	if err != nil {
		return nil, fmt.Errorf("error making request: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response status: %v", response.Status)
	}

	postsBody, err := readAllLimited(response.Body, defaultMaxResponseBodyLength)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %v", err)
	}

	return postsBody, nil
}

func (widget *redditWidget) extractPostsFromSubredditHTML(content []byte) (forumPostList, error) {
	// try to skip everything before the <body> tag since the page has like 300k bytes of embedded CSS
	bodyIndex := bytes.Index(content, []byte("<body>"))
	if bodyIndex != -1 {
		content = content[bodyIndex:]
	}

	doc, err := html.Parse(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}

	nodes := cascadia.QueryAll(doc, redditPostsSelector)
	posts := make(forumPostList, 0, len(nodes))

	for _, node := range nodes {
		if nodeAttributePresent(node, "stickied") {
			continue
		}

		title := nodeAttribute(node, "post-title")
		if title == "" {
			continue
		}

		comments := tryParseInt(nodeAttribute(node, "comment-count"))
		score := tryParseInt(nodeAttribute(node, "score"))
		timePosted, _ := time.Parse("2006-01-02T15:04:05.000000-0700", nodeAttribute(node, "created-timestamp"))
		permalink := nodeAttribute(node, "permalink")
		postType := nodeAttribute(node, "post-type")

		var discussionURL string
		var targetURL string
		var targetURLDomain string
		var crosspost bool
		var thumbnailURL string

		if widget.CommentsURLTemplate == "" {
			discussionURL = fmt.Sprintf("https://www.reddit.com%s", permalink)
		} else {
			subreddit, id := parseRedditPermalink(permalink)
			discussionURL = widget.parseCustomCommentsURL(subreddit, id, permalink)
		}

		if nodeAttributePresent(node, "is-crosspost") {
			crosspost = true
			contentHref := nodeAttribute(node, "content-href")
			subreddit, id := parseRedditPermalink(contentHref)
			if widget.CommentsURLTemplate == "" {
				targetURL = fmt.Sprintf("https://www.reddit.com%s", contentHref)
			} else {
				targetURL = widget.parseCustomCommentsURL(subreddit, id, contentHref)
			}

			targetURLDomain = "r/" + subreddit
		} else {
			if postType != "text" { // this may need further refinement for other post types
				targetURL = nodeAttribute(node, "content-href")
				targetURLDomain = extractDomainFromUrl(targetURL)
			}

			thumbnailNode := cascadia.Query(node, redditThumbnailSelector)
			if thumbnailNode != nil {
				thumbnailURL = html.UnescapeString(nodeAttribute(thumbnailNode, "src"))
			}
		}

		tags := make([]string, 0)

		if widget.ShowFlairs {
			flairNode := cascadia.Query(node, redditFlairSelector)
			if flairNode != nil {
				var text strings.Builder
				nodeCollectText(flairNode, &text)
				trimmed := strings.TrimSpace(text.String())
				if trimmed != "" {
					tags = append(tags, trimmed)
				}
			}
		}

		posts = append(posts, forumPost{
			Title:           title,
			DiscussionUrl:   discussionURL,
			ThumbnailUrl:    thumbnailURL,
			TargetUrl:       targetURL,
			TargetUrlDomain: targetURLDomain,
			CommentCount:    comments,
			Score:           score,
			TimePosted:      timePosted,
			Tags:            tags,
			IsCrosspost:     crosspost,
		})
	}

	return posts, nil
}

var newRedditGuestTokenFetcher = func(client requestDoer) func() (string, error) {
	var lastUpdate time.Time
	var cachedToken string

	return NewSingleflight(func() (string, error) {
		// Caching for 6 hours is a bit arbitrary, the token is valid for 24 hours,
		// but we want to keep the cache time short in the event that a token becomes invalid
		// for whatever reason, since we don't have a way to force refresh it
		if time.Since(lastUpdate) < 6*time.Hour && cachedToken != "" {
			return cachedToken, nil
		}

		token, err := fetchRedditGuestToken(client)
		if err != nil {
			if cachedToken != "" {
				fmt.Printf("Error fetching new reddit guest token, using cached value: %v\n", err)
				return cachedToken, nil
			}
			return "", err
		}

		lastUpdate = time.Now()
		cachedToken = token
		return token, nil
	})
}

func fetchRedditGuestToken(client requestDoer) (string, error) {
	request, err := http.NewRequest("GET", "https://www.reddit.com/", nil)
	if err != nil {
		return "", err
	}

	setBrowserUserAgentHeader(request)

	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code %d when requesting challenge page", response.StatusCode)
	}

	challengeBody, err := readAllLimited(response.Body, defaultMaxResponseBodyLength)
	if err != nil {
		return "", err
	}

	challengeMatches := redditChallengePattern.FindSubmatch(challengeBody)
	tokenMatches := redditTokenPattern.FindSubmatch(challengeBody)

	if challengeMatches == nil {
		return "", fmt.Errorf("no JS challenge found")
	}

	if tokenMatches == nil {
		return "", fmt.Errorf("no token found in challenge page")
	}

	challengeStr := string(challengeMatches[1])
	token := string(tokenMatches[1])
	solution := challengeStr + challengeStr // the JS does: e + e

	params := url.Values{
		"solution":     {solution},
		"js_challenge": {"1"},
		"jsc_token":    {token},
	}
	request, err = http.NewRequest("GET", "https://www.reddit.com/?"+params.Encode(), nil)
	if err != nil {
		return "", err
	}

	setBrowserUserAgentHeader(request)

	response, err = client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code %d when submitting challenge solution", response.StatusCode)
	}

	for _, cookie := range response.Cookies() {
		if cookie.Name == "token_v2" {
			return cookie.Value, nil
		}
	}

	return "", fmt.Errorf("no token_v2 cookie found")
}

func (widget *redditWidget) newClient() (*http.Client, error) {
	var proxy func(*http.Request) (*url.URL, error)

	if widget.Proxy.URL != "" {
		parsedProxyURL, err := url.Parse(widget.Proxy.URL)
		if err != nil {
			return nil, fmt.Errorf("parsing proxy URL: %w", err)
		}
		proxy = http.ProxyURL(parsedProxyURL)
	}

	client := &http.Client{
		Timeout: time.Duration(widget.Proxy.Timeout),
		Transport: &http.Transport{
			Proxy:           proxy,
			TLSClientConfig: &tls.Config{InsecureSkipVerify: widget.Proxy.AllowInsecure},
			DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				host, _, err := net.SplitHostPort(addr)
				if err != nil {
					return nil, err
				}

				tcpConn, err := (&net.Dialer{}).DialContext(ctx, network, addr)
				if err != nil {
					return nil, err
				}

				spec, err := utls.UTLSIdToSpec(utls.HelloFirefox_Auto)
				if err != nil {
					tcpConn.Close()
					return nil, err
				}
				for _, ext := range spec.Extensions {
					// net/http can't speak HTTP/2 over a uTLS conn, so offer only http/1.1.
					if alpn, ok := ext.(*utls.ALPNExtension); ok {
						alpn.AlpnProtocols = []string{"http/1.1"}
					}
				}

				uconn := utls.UClient(tcpConn, &utls.Config{
					ServerName: host,
				}, utls.HelloCustom)
				if err := uconn.ApplyPreset(&spec); err != nil {
					tcpConn.Close()
					return nil, err
				}

				if err := uconn.HandshakeContext(ctx); err != nil {
					tcpConn.Close()
					return nil, err
				}

				return uconn, nil
			},
		}}

	return client, nil
}

func parseRedditPermalink(permalink string) (string, string) {
	parts := strings.Split(strings.Trim(permalink, "/"), "/")
	if len(parts) < 5 {
		return "", ""
	}
	subreddit := parts[1]
	postID := parts[3]
	return subreddit, postID
}
