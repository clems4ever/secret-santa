// Package fakegoogle is a stand-in for Google sign-in used by the development
// server. It shows an account chooser listing test users; picking one signs
// you in as that user. It is only linked into cmd/devserver.
package fakegoogle

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"

	"secretsanta/internal/santa"
)

// DefaultUsers are the selectable test accounts.
var DefaultUsers = []santa.User{
	{ID: "fake:alice", Name: "Alice Martin", Email: "alice@example.com"},
	{ID: "fake:bob", Name: "Bob Chen", Email: "bob@example.com"},
	{ID: "fake:carla", Name: "Carla Gómez", Email: "carla@example.com"},
	{ID: "fake:david", Name: "David Okafor", Email: "david@example.com"},
	{ID: "fake:emma", Name: "Emma Schmidt", Email: "emma@example.com"},
	{ID: "fake:farid", Name: "Farid Haddad", Email: "farid@example.com"},
}

// Provider implements auth.Provider with a fixed list of users.
type Provider struct {
	users []santa.User
}

// New creates a fake provider.
func New(users []santa.User) *Provider { return &Provider{users: users} }

// AuthURL points the browser at the local account chooser.
func (p *Provider) AuthURL(state, redirectURI string) string {
	return "/fake-google/signin?" + url.Values{"state": {state}, "redirect_uri": {redirectURI}}.Encode()
}

// Exchange treats the code as the chosen user's ID.
func (p *Provider) Exchange(_ context.Context, code, _ string) (santa.User, error) {
	for _, u := range p.users {
		if u.ID == code {
			return u, nil
		}
	}
	return santa.User{}, errors.New("unknown test user")
}

// Routes mounts the account chooser.
func (p *Provider) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /fake-google/signin", p.chooser)
}

type entry struct {
	santa.User
	Initial string
	Href    string
	Hue     int
}

func (p *Provider) chooser(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	redirect, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || redirect.Path != "/auth/callback" {
		http.Error(w, "invalid redirect_uri", http.StatusBadRequest)
		return
	}
	entries := make([]entry, len(p.users))
	for i, u := range p.users {
		target := url.URL{Path: "/auth/callback", RawQuery: url.Values{"code": {u.ID}, "state": {q.Get("state")}}.Encode()}
		entries[i] = entry{User: u, Initial: string([]rune(u.Name)[:1]), Href: target.String(), Hue: (i * 57) % 360}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, entries); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

var page = template.Must(template.New("chooser").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Choose an account · Simulated sign-in</title>
<style>
*{box-sizing:border-box}body{margin:0;min-height:100vh;display:grid;place-items:center;padding:16px;
font-family:Inter,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;background:#f1f3f5;color:#212529}
.card{width:100%;max-width:420px;background:#fff;border-radius:16px;box-shadow:0 10px 40px rgba(0,0,0,.08);padding:32px 0 16px}
h1{font-size:22px;font-weight:600;margin:0 32px 4px}p{margin:0 32px 20px;color:#868e96;font-size:14px}
.tag{display:inline-block;margin:0 32px 16px;font-size:11px;font-weight:700;letter-spacing:.06em;text-transform:uppercase;
color:#e8590c;background:#fff4e6;border-radius:999px;padding:4px 10px}
a{display:flex;align-items:center;gap:14px;padding:12px 32px;text-decoration:none;color:inherit;border-top:1px solid #f1f3f5}
a:hover{background:#f8f9fa}.av{width:36px;height:36px;border-radius:50%;display:grid;place-items:center;color:#fff;font-weight:600;flex:none}
.n{font-weight:500;font-size:15px}.e{font-size:13px;color:#868e96}
</style></head><body><main class="card">
<span class="tag">Test mode</span>
<h1>Choose an account</h1>
<p>Simulated Google sign-in. Pick who you want to be.</p>
{{range .}}<a href="{{.Href}}"><span class="av" style="background:hsl({{.Hue}},55%,50%)">{{.Initial}}</span>
<span><div class="n">{{.Name}}</div><div class="e">{{.Email}}</div></span></a>
{{end}}</main></body></html>`))
