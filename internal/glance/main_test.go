package glance

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestServeAppExitsOnStartServerError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	path := filepath.Join(t.TempDir(), "glance.yml")
	cfg := fmt.Sprintf("server:\n  host: 127.0.0.1\n  port: %d\npages:\n  - name: Home\n    columns:\n      - size: full\n", port)
	if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
		t.Fatal(err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- serveApp(path)
	}()

	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("serveApp returned nil error when port was already in use, want non-nil error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serveApp hung instead of exiting when startServer failed")
	}
}

func TestConfigValidate(t *testing.T) {
	const home = "pages: [{name: Home, columns: [{size: full}]}]"
	path := filepath.Join(t.TempDir(), "glance.yml")
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	os.Args = []string{"glance", "--config", path, "config:validate"}

	for _, tc := range []struct {
		name   string
		config string
		want   int
	}{
		{"valid", home, 0},
		{"reserved slug", "pages: [{name: Login, columns: [{size: full}]}]", 1},
		{"invalid secret key", home + "\nauth: {secret-key: short-secret, users: {demo: {password: demo-pass}}}", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.config), 0600); err != nil {
				t.Fatal(err)
			}
			if got := Main(); got != tc.want {
				t.Errorf("config:validate exited with %d, want %d", got, tc.want)
			}
		})
	}
}
