package glance

import (
	"bytes"
	"testing"
)

// The web manifest and the apple-touch-icon link both use AppIconURL. They are
// requested under the base URL, so a user supplied "/assets/" path has to have
// the base URL prepended the same way logo-url and favicon-url do.
func TestAppIconURLRespectsBaseURL(t *testing.T) {
	config, err := newConfigFromYAML([]byte(`
server:
  base-url: /glance
branding:
  app-icon-url: /assets/app-icon.png
pages:
  - name: Home
    columns:
      - size: full
`))
	if err != nil {
		t.Fatalf("parsing config: %v", err)
	}

	app, err := newApplication(config)
	if err != nil {
		t.Fatalf("creating application: %v", err)
	}

	const want = "/glance/assets/app-icon.png"

	if got := app.Config.Branding.AppIconURL; got != want {
		t.Errorf("AppIconURL = %q, want %q", got, want)
	}

	if !bytes.Contains(app.parsedManifest, []byte(want)) {
		t.Errorf("manifest does not contain %q: %s", want, app.parsedManifest)
	}
}
