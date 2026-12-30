package web

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/onepeek/internal/config"
	"github.com/Miklakapi/onepeek/internal/gate"
	"github.com/Miklakapi/onepeek/internal/store"
)

type browser struct {
	t      *testing.T
	client *http.Client
	url    string
	db     store.Store
}

func start(t *testing.T) browser {
	t.Helper()

	db, err := store.Open(filepath.Join(t.TempDir(), "onepeek.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	apps := gate.New([]config.AppConfig{{Name: "affine", OpenFor: time.Minute, MaxOpen: time.Minute}})
	handler, err := New(config.Config{}, db, apps)
	if err != nil {
		t.Fatal(err)
	}

	// The cookies of the login go over HTTPS only.
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	client := server.Client()
	client.Jar, _ = cookiejar.New(nil)

	return browser{t: t, client: client, url: server.URL, db: db}
}

func (b browser) do(method, path, body string, headers ...string) (int, string) {
	b.t.Helper()

	request, err := http.NewRequest(method, b.url+path, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}

	response, err := b.client.Do(request)
	if err != nil {
		b.t.Fatal(err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		b.t.Fatal(err)
	}

	return response.StatusCode, strings.TrimSpace(string(answer))
}

func (b browser) expect(status int, method, path string) string {
	b.t.Helper()

	got, answer := b.do(method, path, "")
	if got != status {
		b.t.Errorf("%s %s = %d %s, want %d", method, path, got, answer, status)
	}

	return answer
}

func (b browser) logIn() {
	b.t.Helper()

	if status, answer := b.do("POST", "/api/account", `{"password": "a long password"}`); status >= 300 {
		b.t.Fatalf("password not set: %d %s", status, answer)
	}
}

func TestThePageIsServedBeforeTheLogin(t *testing.T) {
	b := start(t)

	for _, path := range []string{"/", "/app.js", "/login-form.js", "/api.js", "/logo.svg", "/manifest.json", "/apple-touch-icon.png", "/icon-192.png", "/icon-512.png"} {
		b.expect(http.StatusOK, "GET", path)
	}
}

func TestButtonsNeedALogin(t *testing.T) {
	b := start(t)

	b.expect(http.StatusUnauthorized, "GET", "/api/apps")
	b.expect(http.StatusUnauthorized, "POST", "/api/apps/affine/open")
	b.expect(http.StatusUnauthorized, "POST", "/api/apps/affine/close")
	b.expect(http.StatusForbidden, "GET", "/check/affine")
}

func TestTheProxyPassesOnlyWhileOpen(t *testing.T) {
	b := start(t)
	b.logIn()

	b.expect(http.StatusForbidden, "GET", "/check/affine")

	b.expect(http.StatusNoContent, "POST", "/api/apps/affine/open")
	b.expect(http.StatusNoContent, "GET", "/check/affine")
	if apps := b.expect(http.StatusOK, "GET", "/api/apps"); apps != `[{"name":"affine","left":60}]` {
		t.Errorf("apps = %s", apps)
	}

	b.expect(http.StatusNoContent, "POST", "/api/apps/affine/close")
	b.expect(http.StatusForbidden, "GET", "/check/affine")
}

func TestUnknownApp(t *testing.T) {
	b := start(t)
	b.logIn()

	b.expect(http.StatusNotFound, "POST", "/api/apps/nope/open")
	b.expect(http.StatusForbidden, "GET", "/check/nope")
}

func TestAnotherSiteCannotOpen(t *testing.T) {
	b := start(t)
	b.logIn()

	if status, _ := b.do("POST", "/api/apps/affine/open", "", "Sec-Fetch-Site", "cross-site"); status != http.StatusForbidden {
		t.Errorf("status = %d", status)
	}
	b.expect(http.StatusForbidden, "GET", "/check/affine")
}
