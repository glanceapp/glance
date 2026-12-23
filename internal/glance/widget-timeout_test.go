package glance

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/glanceapp/glance/pkg/sysinfo"
)

type slowRoundTripper time.Duration

func (d slowRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	select {
	case <-time.After(time.Duration(d)):
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("{}")),
			Request:    request,
		}, nil
	case <-request.Context().Done():
		return nil, request.Context().Err()
	}
}

func useSlowTransport(t *testing.T, delay time.Duration) {
	for _, client := range []*http.Client{
		defaultHTTPClient, defaultInsecureHTTPClient,
		noTimeoutHTTPClient, noTimeoutInsecureHTTPClient,
	} {
		original := client.Transport
		client.Transport = slowRoundTripper(delay)
		t.Cleanup(func() { client.Transport = original })
	}
}

func TestConfiguredTimeoutIsRespected(t *testing.T) {
	const responseTime = defaultClientTimeout + time.Second

	tests := []struct {
		name         string
		timeout      time.Duration
		wantTimedOut bool
	}{
		{"longer than the response time", responseTime + time.Second, false},
		{"shorter than the response time", responseTime - 2*time.Second, true},
	}

	for _, tt := range tests {
		for _, allowInsecure := range []bool{false, true} {
			t.Run(ternary(allowInsecure, "insecure ", "")+"monitor site "+tt.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					useSlowTransport(t, responseTime)

					status, err := fetchSiteStatusTask(&SiteStatusRequest{
						DefaultURL:    "http://localhost",
						AllowInsecure: allowInsecure,
						Timeout:       durationField(tt.timeout),
					})
					if err != nil {
						t.Fatalf("unexpected error: %v", err)
					}

					if status.TimedOut != tt.wantTimedOut {
						t.Errorf("got timed out %t, want %t", status.TimedOut, tt.wantTimedOut)
					}
				})
			})
		}

		t.Run("remote server "+tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				useSlowTransport(t, responseTime)

				_, err := fetchRemoteServerInfo(&serverStatsRequest{
					SystemInfoRequest: &sysinfo.SystemInfoRequest{},
					URL:               "http://localhost",
					Timeout:           durationField(tt.timeout),
				})
				if (err != nil) != tt.wantTimedOut {
					t.Errorf("got error %v, want timed out: %t", err, tt.wantTimedOut)
				}
			})
		})
	}
}
