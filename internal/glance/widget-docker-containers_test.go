package glance

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestDockerContainersRemoteSourceURL(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "IPv4 address",
			source: "tcp://127.0.0.1:2375",
			want:   "http://127.0.0.1:2375",
		},
		{
			name:   "hostname",
			source: "tcp://docker.example.com:2375",
			want:   "http://docker.example.com:2375",
		},
		{
			name:   "IPv6 address",
			source: "tcp://[::1]:2375",
			want:   "http://[::1]:2375",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dockerContainersRemoteSourceURL(tt.source)
			if err != nil {
				t.Fatalf("dockerContainersRemoteSourceURL() returned an error: %v", err)
			}

			if got != tt.want {
				t.Errorf("dockerContainersRemoteSourceURL() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFetchDockerContainersClosesSocketConnection(t *testing.T) {
	socketPath := filepath.Join(t.TempDir(), "docker.sock")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}

	closed := make(chan struct{}, 1)

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`[{"Names":["/nginx"],"Image":"nginx","State":"running","Status":"Up 2 hours"}]`))
	}))
	server.Listener.Close()
	server.Listener = listener
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateClosed {
			closed <- struct{}{}
		}
	}
	server.Start()
	defer server.Close()

	containers, err := fetchDockerContainers(socketPath, false, "", false, false, nil)
	if err != nil {
		t.Fatalf("fetchDockerContainers() returned an error: %v", err)
	}

	if len(containers) != 1 || containers[0].Name != "nginx" {
		t.Fatalf("fetchDockerContainers() = %+v, want a single container named nginx", containers)
	}

	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Error("the connection to the Docker socket was left open")
	}
}
