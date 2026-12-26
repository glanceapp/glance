package glance

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCustomAPIRequestContentType(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want []string
	}{
		{"json body", "body: {a: 1}", []string{"application/json"}},
		{"json body with own type", "body: {a: 1}\nheaders: {Content-Type: application/vnd.api+json}", []string{"application/vnd.api+json"}},
		{"json body with own type in lowercase", "body: {a: 1}\nheaders: {content-type: application/vnd.api+json}", []string{"application/vnd.api+json"}},
		{"string body with own type", "body: a=1\nbody-type: string\nheaders: {Content-Type: application/x-www-form-urlencoded}", []string{"application/x-www-form-urlencoded"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Values("Content-Type")
				io.WriteString(w, "{}")
			}))
			defer server.Close()

			request := &CustomAPIRequest{URL: server.URL}
			if err := yaml.Unmarshal([]byte(tt.yaml), request); err != nil {
				t.Fatal(err)
			}
			if err := request.initialize(); err != nil {
				t.Fatal(err)
			}
			if _, err := fetchCustomAPIResponse(t.Context(), request); err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("Content-Type = %q, want %q", got, tt.want)
			}
		})
	}
}
