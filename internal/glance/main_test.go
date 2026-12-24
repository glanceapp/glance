package glance

import (
	"os"
	"path/filepath"
	"testing"
)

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
