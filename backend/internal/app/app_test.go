package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"secretsanta/internal/santa"
)

type stubProvider struct{}

func (stubProvider) AuthURL(state, _ string) string { return "/idp?state=" + state }
func (stubProvider) Exchange(_ context.Context, code, _ string) (santa.User, error) {
	return santa.User{ID: code, Name: code}, nil
}

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestConfigFromEnv(t *testing.T) {
	c, err := ConfigFromEnv(env(nil))
	if err != nil || c.Addr != ":8080" || c.SessionKey != nil {
		t.Fatalf("defaults = %+v %v", c, err)
	}
	c, err = ConfigFromEnv(env(map[string]string{
		"ADDR": ":9", "PUBLIC_URL": "https://x", "STATIC_DIR": "d", "DATA_FILE": "f",
		"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "sec", "SESSION_SECRET": strings.Repeat("s", 32),
	}))
	if err != nil || c.Addr != ":9" || c.PublicURL != "https://x" || c.StaticDir != "d" || c.DataFile != "f" ||
		c.GoogleClientID != "id" || c.GoogleClientSecret != "sec" || len(c.SessionKey) != 32 {
		t.Fatalf("parsed = %+v %v", c, err)
	}
	if _, err := ConfigFromEnv(env(map[string]string{"SESSION_SECRET": "short"})); err == nil {
		t.Fatal("short secret should fail")
	}
}

func testDeps() Deps {
	d := DefaultDeps(stubProvider{})
	d.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	return d
}

func TestDefaultDeps(t *testing.T) {
	d := DefaultDeps(stubProvider{})
	if a, b := d.NewID(), d.NewID(); a == b || len(a) != 16 {
		t.Fatalf("ids %q %q", a, b)
	}
	if d.Now == nil || d.Shuffle == nil || d.Logger == nil {
		t.Fatal("missing deps")
	}
}

func staticDir(t *testing.T) string {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>app</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("js"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestHandlerEndToEnd(t *testing.T) {
	dir := staticDir(t)
	d := testDeps()
	mounted := false
	d.Mount = func(mux *http.ServeMux) {
		mounted = true
		mux.HandleFunc("GET /extra", func(http.ResponseWriter, *http.Request) {})
	}
	cfg := Config{StaticDir: dir, DataFile: filepath.Join(t.TempDir(), "db.json"), SessionKey: []byte(strings.Repeat("k", 32))}
	h, err := NewHandler(&cfg, d)
	if err != nil || !mounted {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := srv.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	get := func(path string, cookies ...*http.Cookie) fetched {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+path, http.NoBody)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		return fetch(t, client, req)
	}
	body := func(f fetched) string { return f.Body }

	if res := get("/healthz"); body(res) != "ok" || res.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatal("healthz / headers")
	}
	if res := get("/p/some-project"); !strings.Contains(body(res), "app") {
		t.Fatal("SPA fallback")
	}
	if res := get("/assets/app.js"); body(res) != "js" || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatal("asset")
	}
	if res := get("/api/unknown"); res.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown api = %d", res.StatusCode)
	}
	if res := get("/api/me"); res.StatusCode != http.StatusOK || strings.TrimSpace(res.Body) != "null" {
		t.Fatalf("signed-out me = %d %q", res.StatusCode, res.Body)
	}
	if res := get("/api/projects"); res.StatusCode != http.StatusUnauthorized {
		t.Fatal("projects should need auth")
	}

	login := get("/auth/login?next=/p/x")
	state := login.Cookies()[0]
	cb := get("/auth/callback?code=alice&state="+strings.TrimPrefix(login.Header.Get("Location"), "/idp?state="), state)
	if cb.StatusCode != http.StatusFound || cb.Header.Get("Location") != "/p/x" {
		t.Fatalf("callback = %d", cb.StatusCode)
	}
	var session *http.Cookie
	for _, c := range cb.Cookies() {
		if c.Value != "" {
			session = c
		}
	}
	if res := get("/api/me", session); !strings.Contains(body(res), `"alice"`) {
		t.Fatal("authenticated me failed")
	}
}

// fetched is a response read in full, with its body closed.
type fetched struct {
	StatusCode int
	Header     http.Header
	Body       string
	cookies    []*http.Cookie
}

func (f fetched) Cookies() []*http.Cookie { return f.cookies }

func fetch(t *testing.T, client *http.Client, req *http.Request) fetched {
	t.Helper()
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return fetched{StatusCode: res.StatusCode, Header: res.Header, Body: string(b), cookies: res.Cookies()}
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestHandlerDefaults(t *testing.T) {
	h, err := NewHandler(&Config{}, testDeps())
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", http.NoBody))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	bad := filepath.Join(t.TempDir(), "db.json")
	if err := os.WriteFile(bad, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewHandler(&Config{DataFile: bad}, testDeps()); err == nil {
		t.Fatal("corrupt data file should fail")
	}
}

func TestServe(t *testing.T) {
	l := listen(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- Serve(ctx, l, http.NotFoundHandler()) }()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+l.Addr().String()+"/", http.NoBody)
	if res := fetch(t, http.DefaultClient, req); res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", res.StatusCode)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	l = listen(t)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-func() chan error {
		c := make(chan error, 1)
		go func() { c <- Serve(context.Background(), l, nil) }()
		return c
	}():
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("closed listener err = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not return")
	}
}

func TestLoadConfigLanguage(t *testing.T) {
	c, err := LoadConfig(nil, env(nil))
	if err != nil || c.DefaultLanguage != "en" {
		t.Fatalf("default = %q %v", c.DefaultLanguage, err)
	}
	c, _ = LoadConfig(nil, env(map[string]string{"DEFAULT_LANGUAGE": "FR"}))
	if c.DefaultLanguage != "fr" {
		t.Fatalf("env = %q", c.DefaultLanguage)
	}
	c, err = LoadConfig([]string{"--default-language=en", "--addr", ":9"}, env(map[string]string{"DEFAULT_LANGUAGE": "fr"}))
	if err != nil || c.DefaultLanguage != "en" || c.Addr != ":9" {
		t.Fatalf("flag should win over env: %+v %v", c, err)
	}
	for _, args := range [][]string{{"--default-language", "de"}, {"--bogus"}} {
		if _, err := LoadConfig(args, env(nil)); err == nil {
			t.Errorf("%v should fail", args)
		}
	}
	if _, err := LoadConfig(nil, env(map[string]string{"DEFAULT_LANGUAGE": "es"})); err == nil {
		t.Error("unsupported env language should fail")
	}
	if _, err := LoadConfig(nil, env(map[string]string{"SESSION_SECRET": "short"})); err == nil {
		t.Error("env errors should propagate")
	}
}

func TestPublicConfigEndpoint(t *testing.T) {
	h, _ := NewHandler(&Config{DefaultLanguage: "fr"}, testDeps())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/config", http.NoBody))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"defaultLanguage":"fr"}` {
		t.Fatalf("config = %d %s", rec.Code, rec.Body.String())
	}
}

func TestHandlerRejectsMissingStaticDir(t *testing.T) {
	if _, err := NewHandler(&Config{StaticDir: filepath.Join(t.TempDir(), "missing")}, testDeps()); err == nil {
		t.Fatal("a missing static directory should fail at startup")
	}
}

func TestSPAStaysInsideItsDirectory(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "site")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("index"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(parent, "secret.txt"), filepath.Join(dir, "link.txt")); err != nil {
		t.Fatal(err)
	}
	h, err := SPA(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"/../secret.txt", "/%2e%2e/secret.txt", "/link.txt"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
		req.URL.Path = target
		h.ServeHTTP(rec, req)
		if strings.Contains(rec.Body.String(), "secret") {
			t.Fatalf("%s escaped the static directory: %q", target, rec.Body.String())
		}
	}
}
