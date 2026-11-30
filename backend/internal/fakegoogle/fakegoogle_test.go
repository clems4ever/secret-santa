package fakegoogle

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestProvider(t *testing.T) {
	p := New(DefaultUsers)
	u, _ := url.Parse(p.AuthURL("st", "http://h/auth/callback"))
	if u.Path != "/fake-google/signin" || u.Query().Get("state") != "st" {
		t.Fatalf("auth url %s", u)
	}
	if got, err := p.Exchange(context.Background(), "fake:bob", ""); err != nil || got.Name != "Bob Chen" {
		t.Fatalf("exchange %v %v", got, err)
	}
	if _, err := p.Exchange(context.Background(), "nobody", ""); err == nil {
		t.Fatal("unknown user should fail")
	}
}

func TestChooser(t *testing.T) {
	mux := http.NewServeMux()
	New(DefaultUsers).Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/fake-google/signin?state=st&redirect_uri=http%3A%2F%2Fh%2Fauth%2Fcallback", http.NoBody))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Alice Martin") || !strings.Contains(body, "/auth/callback?code=fake%3Aalice&amp;state=st") {
		t.Fatalf("chooser = %d %s", rec.Code, body)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/fake-google/signin?redirect_uri=http%3A%2F%2Fevil%2Fx", http.NoBody))
	if rec.Code != 400 {
		t.Fatalf("bad redirect = %d", rec.Code)
	}
}
