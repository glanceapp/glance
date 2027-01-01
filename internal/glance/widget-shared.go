package glance

import (
	"math"
	"sort"
	"time"
)

const twitchGqlEndpoint = "https://gql.twitch.tv/gql"
const twitchGqlClientId = "kimne78kx3ncx6brgo4mv6wki5h1ko"

var forumPostsTemplate = mustParseTemplate("forum-posts.html", "widget-base.html")

type forumPost struct {
	Title           string
	DiscussionUrl   string
	TargetUrl       string
	TargetUrlDomain string
	ThumbnailUrl    string
	CommentCount    int
	Score           int
	Engagement      float64
	TimePosted      time.Time
	Tags            []string
	Subreddit       string
	IsCrosspost     bool
}

type forumPostList []forumPost

func (p forumPost) filterableField(field string) any {
	switch field {
	case "title":
		return p.Title
	case "comments":
		return p.CommentCount
	case "points":
		return p.Score
	case "posted":
		return p.TimePosted
	default:
		return nil
	}
}

const depreciatePostsOlderThanHours = 7
const maxDepreciation = 0.9
const maxDepreciationAfterHours = 24

func (p forumPostList) calculateEngagement() {
	var totalComments int
	var totalScore int

	for i := range p {
		totalComments += p[i].CommentCount
		totalScore += p[i].Score
	}

	numberOfPosts := float64(len(p))
	// The averages must not be 0, otherwise the engagement of every post would be NaN
	averageComments := float64(max(totalComments, 1)) / numberOfPosts
	averageScore := float64(max(totalScore, 1)) / numberOfPosts

	for i := range p {
		p[i].Engagement = (float64(p[i].CommentCount)/averageComments + float64(p[i].Score)/averageScore) / 2

		elapsed := time.Since(p[i].TimePosted)

		if elapsed < time.Hour*depreciatePostsOlderThanHours {
			continue
		}

		p[i].Engagement *= 1.0 - (math.Min(elapsed.Hours()-depreciatePostsOlderThanHours, maxDepreciationAfterHours)/maxDepreciationAfterHours)*maxDepreciation
	}
}

func (p forumPostList) sortByEngagement() {
	sort.Slice(p, func(i, j int) bool {
		return p[i].Engagement > p[j].Engagement
	})
}
