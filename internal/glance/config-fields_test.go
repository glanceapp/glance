package glance

import (
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestProxyOptionsFieldUnmarshalYAML(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		want    proxyOptionsField
		wantErr bool
	}{
		{
			name: "string",
			yaml: `http://user:pass@localhost:8080`,
			want: proxyOptionsField{URL: "http://user:pass@localhost:8080", Timeout: durationField(defaultClientTimeout)},
		},
		{
			name: "object with all properties",
			yaml: `{url: "http://localhost:8080", allow-insecure: true, timeout: 10s}`,
			want: proxyOptionsField{URL: "http://localhost:8080", AllowInsecure: true, Timeout: durationField(10 * time.Second)},
		},
		{
			name: "object with only a URL",
			yaml: `{url: "http://localhost:8080"}`,
			want: proxyOptionsField{URL: "http://localhost:8080", Timeout: durationField(defaultClientTimeout)},
		},
		{
			name: "object without a URL",
			yaml: `{allow-insecure: true}`,
			want: proxyOptionsField{AllowInsecure: true},
		},
		{name: "string with an invalid URL", yaml: `"://localhost"`, wantErr: true},
		{name: "object with an invalid URL", yaml: `{url: "://localhost"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got proxyOptionsField
			err := yaml.Unmarshal([]byte(tt.yaml), &got)

			if (err != nil) != tt.wantErr {
				t.Fatalf("got error %v, want error: %t", err, tt.wantErr)
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
