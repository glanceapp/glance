package glance

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const notFoundTestConfig = `
pages:
  - name: Home
    columns:
      - size: full
  - name: Media
    columns:
      - size: full
`

func newNotFoundTestApplication(t *testing.T, yaml string) *application {
	t.Helper()

	cfg, err := newConfigFromYAML([]byte(yaml))
	if err != nil {
		t.Fatalf("parsing config: %v", err)
	}

	app, err := newApplication(cfg)
	if err != nil {
		t.Fatalf("creating application: %v", err)
	}

	return app
}

func serveRequest(app *application, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	app.routes().ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestNotFoundPageForUnknownSlug(t *testing.T) {
	app := newNotFoundTestApplication(t, notFoundTestConfig)

	for _, target := range []string{"/old-page", "/old/nested/path"} {
		rec := serveRequest(app, http.MethodGet, target)

		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", target, rec.Code, http.StatusNotFound)
		}

		body := rec.Body.String()
		if !strings.Contains(body, "Page not found") {
			t.Errorf("%s: body does not contain the not found message", target)
		}
		if !strings.Contains(body, `href="/media"`) || !strings.Contains(body, ">Media</a>") {
			t.Errorf("%s: body does not link to the configured Media page", target)
		}
		if !strings.Contains(body, `href="/home"`) {
			t.Errorf("%s: body does not link to the configured Home page", target)
		}
	}
}

func TestNotFoundAPIPlainText(t *testing.T) {
	app := newNotFoundTestApplication(t, notFoundTestConfig)

	rec := serveRequest(app, http.MethodGet, "/api/pages/missing/content/")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := rec.Body.String(); got != "Page not found" {
		t.Errorf("body = %q, want plain text %q", got, "Page not found")
	}
}

func TestNotFoundHidesPagesWhenUnauthorized(t *testing.T) {
	secret, err := makeAuthSecretKey(AUTH_SECRET_KEY_LENGTH)
	if err != nil {
		t.Fatalf("generating auth secret key: %v", err)
	}
	secretBytes, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		t.Fatalf("decoding auth secret key: %v", err)
	}

	yaml := fmt.Sprintf(`%s
auth:
  secret-key: %s
  users:
    demo:
      password: demo-pass
`, notFoundTestConfig, secret)

	app := newNotFoundTestApplication(t, yaml)

	// Nested paths hit the catch-all route, which calls handleNotFound directly
	// instead of redirecting unknown single-segment slugs to the login page.
	rec := serveRequest(app, http.MethodGet, "/old/page")
	if rec.Code != http.StatusNotFound {
		t.Errorf("unauthenticated status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Page not found") {
		t.Error("unauthenticated body does not contain the not found message")
	}
	if strings.Contains(body, `href="/media"`) {
		t.Error("unauthenticated not found page lists configured pages")
	}

	token, err := generateSessionToken("demo", secretBytes, time.Now())
	if err != nil {
		t.Fatalf("generating session token: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/old/page", nil)
	req.AddCookie(&http.Cookie{Name: AUTH_SESSION_COOKIE_NAME, Value: token})
	rec = httptest.NewRecorder()
	app.routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("authenticated status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if body := rec.Body.String(); !strings.Contains(body, `href="/media"`) {
		t.Error("authenticated not found page does not list the configured pages")
	}
}

func TestKnownPagesStillRenderWithCatchAllRoute(t *testing.T) {
	app := newNotFoundTestApplication(t, notFoundTestConfig)

	for _, tc := range []struct {
		target string
		body   string
	}{
		{"/", "Home"},
		{"/media", "Media"},
	} {
		rec := serveRequest(app, http.MethodGet, tc.target)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want %d", tc.target, rec.Code, http.StatusOK)
		}
		if body := rec.Body.String(); !strings.Contains(body, tc.body) {
			t.Errorf("%s: body does not contain %q", tc.target, tc.body)
		}
	}
}
