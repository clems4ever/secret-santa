package auth

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"secretsanta/internal/santa"
)

const stateCookie = "ss_oauth"

// Provider is an OAuth identity provider such as Google.
type Provider interface {
	// AuthURL is where the browser is sent to sign in.
	AuthURL(state, redirectURI string) string
	// Exchange turns an authorization code into a user.
	Exchange(ctx context.Context, code, redirectURI string) (santa.User, error)
}

// Flow implements the /auth/login, /auth/callback and /auth/logout endpoints.
type Flow struct {
	Provider  Provider
	Sessions  *Sessions
	PublicURL string // optional; derived from the request when empty
	NewState  func() string
}

// Routes registers the auth endpoints.
func (f *Flow) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/login", f.login)
	mux.HandleFunc("GET /auth/callback", f.callback)
	mux.HandleFunc("POST /auth/logout", f.logout)
}

func (f *Flow) redirectURI(r *http.Request) string {
	base := strings.TrimRight(f.PublicURL, "/")
	if base == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		if p := r.Header.Get("X-Forwarded-Proto"); p == "http" || p == "https" {
			scheme = p
		}
		base = scheme + "://" + r.Host
	}
	return base + "/auth/callback"
}

// SafeNext accepts only same-site relative paths, preventing open redirects.
func SafeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "\\") {
		return "/"
	}
	return next
}

func (f *Flow) login(w http.ResponseWriter, r *http.Request) {
	state := f.NewState()
	next := SafeNext(r.URL.Query().Get("next"))
	v := url.Values{"s": {state}, "n": {next}}
	c := f.Sessions.cookie(stateCookie, v.Encode(), 600)
	http.SetCookie(w, c)
	http.Redirect(w, r, f.Provider.AuthURL(state, f.redirectURI(r)), http.StatusFound) //nolint:gosec // G710: the identity provider's own sign-in URL
}

func (f *Flow) callback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(stateCookie)
	if err != nil {
		http.Error(w, "sign-in expired, please try again", http.StatusBadRequest)
		return
	}
	saved, _ := url.ParseQuery(c.Value)
	q := r.URL.Query()
	if saved.Get("s") == "" || saved.Get("s") != q.Get("state") {
		http.Error(w, "invalid sign-in state", http.StatusBadRequest)
		return
	}
	http.SetCookie(w, f.Sessions.cookie(stateCookie, "", -1))
	if q.Get("error") != "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	u, err := f.Provider.Exchange(r.Context(), q.Get("code"), f.redirectURI(r))
	if err != nil {
		http.Error(w, "sign-in failed", http.StatusBadGateway)
		return
	}
	f.Sessions.Issue(w, u)
	http.Redirect(w, r, SafeNext(saved.Get("n")), http.StatusFound) //nolint:gosec // G710: SafeNext only allows same-site relative paths
}

func (f *Flow) logout(w http.ResponseWriter, _ *http.Request) {
	f.Sessions.Clear(w)
	w.WriteHeader(http.StatusNoContent)
}
