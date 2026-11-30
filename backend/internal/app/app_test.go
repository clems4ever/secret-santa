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
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>app</html>"), 0o644)
	os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("js"), 0o644)
	return dir
}

func TestHandlerEndToEnd(t *testing.T) {
	dir := staticDir(t)
	d := testDeps()
	mounted := false
	d.Mount = func(mux *http.ServeMux) {
		mounted = true
		mux.HandleFunc("GET /extra", func(w http.ResponseWriter, _ *http.Request) {})
	}
	cfg := Config{StaticDir: dir, DataFile: filepath.Join(t.TempDir(), "db.json"), SessionKey: []byte(strings.Repeat("k", 32))}
	h, err := NewHandler(cfg, d)
	if err != nil || !mounted {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := srv.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	get := func(path string, cookies ...*http.Cookie) *http.Response {
		req, _ := http.NewRequest("GET", srv.URL+path, nil)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	body := func(res *http.Response) string { b, _ := io.ReadAll(res.Body); res.Body.Close(); return string(b) }

	if res := get("/healthz"); body(res) != "ok" || res.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatal("healthz / headers")
	}
	if res := get("/p/some-project"); !strings.Contains(body(res), "app") {
		t.Fatal("SPA fallback")
	}
	if res := get("/assets/app.js"); body(res) != "js" || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
		t.Fatal("asset")
	}
	if res := get("/api/unknown"); res.StatusCode != 404 {
		t.Fatalf("unknown api = %d", res.StatusCode)
	}
	if res := get("/api/me"); res.StatusCode != 401 {
		t.Fatal("me should need auth")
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

func TestHandlerDefaults(t *testing.T) {
	h, err := NewHandler(Config{}, testDeps())
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	bad := filepath.Join(t.TempDir(), "db.json")
	os.WriteFile(bad, []byte("{"), 0o644)
	if _, err := NewHandler(Config{DataFile: bad}, testDeps()); err == nil {
		t.Fatal("corrupt data file should fail")
	}
}

func TestServe(t *testing.T) {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- Serve(ctx, l, http.NotFoundHandler()) }()
	res, err := http.Get("http://" + l.Addr().String() + "/")
	if err != nil || res.StatusCode != 404 {
		t.Fatal(err)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	l, _ = net.Listen("tcp", "127.0.0.1:0")
	l.Close()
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
	h, _ := NewHandler(Config{DefaultLanguage: "fr"}, testDeps())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/config", nil))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"defaultLanguage":"fr"}` {
		t.Fatalf("config = %d %s", rec.Code, rec.Body.String())
	}
}
