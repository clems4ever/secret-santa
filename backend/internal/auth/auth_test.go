package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"secretsanta/internal/santa"
)

var alice = santa.User{ID: "a", Name: "Alice", Email: "a@x"}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestSessionsRoundTrip(t *testing.T) {
	c := &clock{time.Unix(1000, 0)}
	s := NewSessions([]byte("k"), time.Hour, c.now, true)
	tok := s.Encode(alice)
	if u, ok := s.Decode(tok); !ok || u != alice {
		t.Fatalf("decode = %v %v", u, ok)
	}
	body, _, _ := strings.Cut(tok, ".")
	bad := []string{
		"", "nodot", body + ".wrong",
		"!!!." + s.sign("!!!"),
		base64.RawURLEncoding.EncodeToString([]byte("{bad")) + "." + s.sign(base64.RawURLEncoding.EncodeToString([]byte("{bad"))),
	}
	for _, b := range bad {
		if _, ok := s.Decode(b); ok {
			t.Errorf("Decode(%q) should fail", b)
		}
	}
	other := NewSessions([]byte("other"), time.Hour, c.now, true)
	if _, ok := other.Decode(tok); ok {
		t.Fatal("token signed with another key accepted")
	}
	c.t = c.t.Add(2 * time.Hour)
	if _, ok := s.Decode(tok); ok {
		t.Fatal("expired token accepted")
	}
}

func TestSessionCookies(t *testing.T) {
	s := NewSessions([]byte("k"), time.Hour, time.Now, true)
	rec := httptest.NewRecorder()
	s.Issue(rec, alice)
	c := rec.Result().Cookies()[0]
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Name != SessionCookie {
		t.Fatalf("bad cookie %+v", c)
	}
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", http.NoBody)
	if _, ok := s.User(req); ok {
		t.Fatal("no cookie should mean no user")
	}
	req.AddCookie(c)
	if u, ok := s.User(req); !ok || u.ID != "a" {
		t.Fatal("cookie user not found")
	}
	rec = httptest.NewRecorder()
	s.Clear(rec)
	if rec.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("clear should expire the cookie")
	}
}

func TestRandomToken(t *testing.T) {
	a, b := RandomToken(16), RandomToken(16)
	if a == b || len(a) != 22 {
		t.Fatalf("tokens %q %q", a, b)
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"/p/abc": "/p/abc", "": "/", "https://evil": "/", "//evil.com": "/", "/\\evil": "/",
	} {
		if got := SafeNext(in); got != want {
			t.Errorf("SafeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

type stubProvider struct {
	gotRedirect string
	err         error
}

func (p *stubProvider) AuthURL(state, redirectURI string) string {
	p.gotRedirect = redirectURI
	return "https://idp.test/auth?state=" + state
}

func (p *stubProvider) Exchange(_ context.Context, code, redirectURI string) (santa.User, error) {
	p.gotRedirect = redirectURI
	if p.err != nil {
		return santa.User{}, p.err
	}
	return santa.User{ID: code, Name: code}, nil
}

func newFlow(p Provider, public string) (*Flow, *http.ServeMux) {
	f := &Flow{Provider: p, Sessions: NewSessions([]byte("k"), time.Hour, time.Now, false), PublicURL: public, NewState: func() string { return "st" }}
	mux := http.NewServeMux()
	f.Routes(mux)
	return f, mux
}

// result is a recorded response whose body has already been closed.
type result struct {
	StatusCode int
	Header     http.Header
	cookies    []*http.Cookie
}

func (r result) Cookies() []*http.Cookie { return r.cookies }

func do(mux http.Handler, method, target string, cookies ...*http.Cookie) result {
	req := httptest.NewRequestWithContext(context.Background(), method, target, http.NoBody)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	res := rec.Result()
	defer func() { _ = res.Body.Close() }()
	return result{StatusCode: res.StatusCode, Header: res.Header, cookies: res.Cookies()}
}

func cookie(res result, name string) *http.Cookie {
	for _, c := range res.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestLoginCallbackFlow(t *testing.T) {
	p := &stubProvider{}
	f, mux := newFlow(p, "")
	res := do(mux, "GET", "/auth/login?next=/p/xyz")
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "https://idp.test/auth?state=st" {
		t.Fatalf("login redirect = %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	if p.gotRedirect != "http://example.com/auth/callback" {
		t.Fatalf("redirect uri = %s", p.gotRedirect)
	}
	state := cookie(res, stateCookie)

	res = do(mux, "GET", "/auth/callback?code=bob&state=st", state)
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/p/xyz" {
		t.Fatalf("callback = %d %s", res.StatusCode, res.Header.Get("Location"))
	}
	sess := cookie(res, SessionCookie)
	if u, ok := f.Sessions.Decode(sess.Value); !ok || u.ID != "bob" {
		t.Fatal("session not issued")
	}

	res = do(mux, "POST", "/auth/logout", sess)
	if res.StatusCode != http.StatusNoContent || cookie(res, SessionCookie).MaxAge >= 0 {
		t.Fatal("logout should clear cookie")
	}
}

func TestCallbackFailures(t *testing.T) {
	p := &stubProvider{}
	_, mux := newFlow(p, "https://santa.test/")
	res := do(mux, "GET", "/auth/login")
	if p.gotRedirect != "https://santa.test/auth/callback" {
		t.Fatalf("public url not used: %s", p.gotRedirect)
	}
	state := cookie(res, stateCookie)

	if res := do(mux, "GET", "/auth/callback?code=x&state=st"); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing cookie = %d", res.StatusCode)
	}
	if res := do(mux, "GET", "/auth/callback?code=x&state=other", state); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("state mismatch = %d", res.StatusCode)
	}
	if res := do(mux, "GET", "/auth/callback?error=access_denied&state=st", state); res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/" {
		t.Fatalf("denied = %d", res.StatusCode)
	}
	p.err = errors.New("boom")
	if res := do(mux, "GET", "/auth/callback?code=x&state=st", state); res.StatusCode != http.StatusBadGateway {
		t.Fatalf("exchange error = %d", res.StatusCode)
	}
}

func TestRedirectURIFromRequest(t *testing.T) {
	f := &Flow{}
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", http.NoBody)
	r.Host = "h.test"
	r.Header.Set("X-Forwarded-Proto", "https")
	if got := f.redirectURI(r); got != "https://h.test/auth/callback" {
		t.Fatal(got)
	}
	r = httptest.NewRequestWithContext(context.Background(), http.MethodGet, "https://h.test/", http.NoBody)
	if got := f.redirectURI(r); got != "https://h.test/auth/callback" {
		t.Fatal(got)
	}
}

func googleServer(t *testing.T, tokenStatus int, token, info string) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}
		if r.Form.Get("code") != "c0de" || r.Form.Get("client_secret") != "sec" || r.Form.Get("grant_type") != "authorization_code" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		w.WriteHeader(tokenStatus)
		_, _ = w.Write([]byte(`{"access_token":"` + token + `"}`))
	})
	mux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "unauth", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(info))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func newTestGoogle(srv *httptest.Server) *Google {
	g := NewGoogle("cid", "sec", srv.Client())
	g.TokenEndpoint, g.User = srv.URL+"/token", srv.URL+"/userinfo"
	return g
}

func TestGoogleAuthURL(t *testing.T) {
	g := NewGoogle("cid", "sec", http.DefaultClient)
	u, _ := url.Parse(g.AuthURL("st", "https://app/auth/callback"))
	q := u.Query()
	if u.Host != "accounts.google.com" || q.Get("client_id") != "cid" || q.Get("state") != "st" ||
		q.Get("redirect_uri") != "https://app/auth/callback" || q.Get("scope") != "openid email profile" {
		t.Fatalf("bad auth url %s", u)
	}
}

func TestGoogleExchange(t *testing.T) {
	srv := googleServer(t, 200, "tok", `{"sub":"42","email":"a@x","email_verified":true,"name":"Ann","picture":"http://p"}`)
	u, err := newTestGoogle(srv).Exchange(context.Background(), "c0de", "https://app/cb")
	if err != nil {
		t.Fatal(err)
	}
	if u != (santa.User{ID: "google:42", Email: "a@x", Name: "Ann", Picture: "http://p"}) {
		t.Fatalf("user = %+v", u)
	}
	srv = googleServer(t, 200, "tok", `{"sub":"42","email":"a@x","email_verified":true}`)
	if u, _ := newTestGoogle(srv).Exchange(context.Background(), "c0de", ""); u.Name != "a@x" {
		t.Fatal("name should fall back to email")
	}
}

func TestGoogleExchangeErrors(t *testing.T) {
	ctx := context.Background()
	cases := map[string]*Google{
		"token status": newTestGoogle(googleServer(t, 500, "tok", "")),
		"empty token":  newTestGoogle(googleServer(t, 200, "", "")),
		"wrong token":  newTestGoogle(googleServer(t, 200, "nope", "")),
		"unverified":   newTestGoogle(googleServer(t, 200, "tok", `{"sub":"1","email_verified":false}`)),
		"bad json":     newTestGoogle(googleServer(t, 200, "tok", `{`)),
		"unreachable":  {TokenEndpoint: "http://127.0.0.1:1/token", HTTP: http.DefaultClient}, //nolint:gosec // G101: test URL, not a credential
	}
	for name, g := range cases {
		if _, err := g.Exchange(ctx, "c0de", ""); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := NewGoogle("a", "b", http.DefaultClient).Exchange(ctx, "", ""); err == nil {
		t.Error("missing code should fail")
	}
}
