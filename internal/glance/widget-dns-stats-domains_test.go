package glance

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestDNSStatsSkipsBlockedDomainWithoutName(t *testing.T) {
	tests := []struct {
		service  string
		response string
	}{
		{dnsServiceAdguard, `{
			"num_dns_queries": 100,
			"num_blocked_filtering": 10,
			"top_blocked_domains": [{"a.example": 5}, {"": 3}, {"b.example": 2}]
		}`},
		{dnsServiceTechnitium, `{"response": {
			"stats": {"totalQueries": 100, "totalBlocked": 10},
			"topBlockedDomains": [{"name": "a.example", "hits": 5}, {"name": "", "hits": 3}, {"name": "b.example", "hits": 2}]
		}}`},
	}

	want := []dnsStatsBlockedDomain{{"a.example", 50}, {"b.example", 20}}

	for _, tt := range tests {
		t.Run(tt.service, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, tt.response)
			}))
			defer server.Close()

			widget := &dnsStatsWidget{Service: tt.service, URL: server.URL, Token: "token", HideGraph: true}
			if err := widget.initialize(); err != nil {
				t.Fatal(err)
			}

			widget.update(t.Context())
			if widget.Error != nil {
				t.Fatal(widget.Error)
			}
			if !slices.Equal(widget.Stats.TopBlockedDomains, want) {
				t.Errorf("top blocked domains = %v, want %v", widget.Stats.TopBlockedDomains, want)
			}
		})
	}
}
