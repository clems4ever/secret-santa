// Package api exposes the Secret Santa JSON API.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"secretsanta/internal/santa"
)

// Authenticator resolves the signed-in user from a request.
type Authenticator interface {
	User(r *http.Request) (santa.User, bool)
}

// API holds the HTTP handlers.
type API struct {
	svc  *santa.Service
	auth Authenticator
	log  *slog.Logger
}

// New creates the API.
func New(svc *santa.Service, auth Authenticator, log *slog.Logger) *API {
	return &API{svc: svc, auth: auth, log: log}
}

// Routes registers the API endpoints.
func (a *API) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/me", a.me)
	mux.HandleFunc("GET /api/projects", a.authed(a.list))
	mux.HandleFunc("POST /api/projects", a.authed(a.create))
	mux.HandleFunc("GET /api/projects/{id}", a.authed(a.get))
	mux.HandleFunc("DELETE /api/projects/{id}", a.authed(a.delete))
	mux.HandleFunc("PATCH /api/projects/{id}", a.authed(a.update))
	mux.HandleFunc("POST /api/projects/{id}/join", a.authed(a.join))
	mux.HandleFunc("POST /api/projects/{id}/leave", a.authed(a.leave))
	mux.HandleFunc("POST /api/projects/{id}/draw", a.authed(a.draw))
	mux.HandleFunc("POST /api/projects/{id}/redraw", a.authed(a.redraw))
	mux.HandleFunc("GET /api/projects/{id}/matches", a.authed(a.matches))
	mux.HandleFunc("DELETE /api/projects/{id}/members/{member}", a.authed(a.removeMember))
}

type handler func(w http.ResponseWriter, r *http.Request, u santa.User)

func (a *API) authed(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := a.auth.User(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthenticated", "please sign in")
			return
		}
		h(w, r, u)
	}
}

// Person is the public view of a member.
type Person struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Picture string `json:"picture,omitempty"`
}

// ProjectView is what a user sees of a project.
type ProjectView struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	EventDate   *string    `json:"eventDate"`
	CreatedAt   time.Time  `json:"createdAt"`
	DrawnAt     *time.Time `json:"drawnAt"`
	Owner       Person     `json:"owner"`
	Members     []Person   `json:"members"`
	IsOwner     bool       `json:"isOwner"`
	IsMember    bool       `json:"isMember"`
	Giftee      *Person    `json:"giftee"`
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// person is what other people see of a member: never the full last name.
func person(u santa.User) Person {
	return Person{ID: u.ID, Name: santa.PublicName(u.Name), Picture: u.Picture}
}

func view(p *santa.Project, viewer string) ProjectView {
	v := ProjectView{
		ID: p.ID, Title: p.Title, Description: p.Description,
		CreatedAt: p.CreatedAt, DrawnAt: p.DrawnAt,
		EventDate: optional(p.EventDate),
		Members:   make([]Person, 0, len(p.Members)),
		IsOwner:   p.OwnerID == viewer,
		IsMember:  p.IsMember(viewer),
	}
	for _, m := range p.Members {
		v.Members = append(v.Members, person(m))
		if m.ID == p.OwnerID {
			v.Owner = person(m)
		}
	}
	if to, ok := p.Assignments[viewer]; ok {
		if m, ok := p.Member(to); ok {
			pm := person(m)
			v.Giftee = &pm
		}
	}
	return v
}

// me returns the signed-in user, or null. Being signed out is a normal state
// for this endpoint, so it is not answered with an error status (which
// browsers would log as a console error on every visit).
func (a *API) me(w http.ResponseWriter, r *http.Request) {
	if u, ok := a.auth.User(r); ok {
		writeJSON(w, http.StatusOK, u)
		return
	}
	writeJSON(w, http.StatusOK, nil)
}

func (a *API) list(w http.ResponseWriter, r *http.Request, u santa.User) {
	ps, err := a.svc.ListFor(r.Context(), u.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]ProjectView, 0, len(ps))
	for _, p := range ps {
		out = append(out, view(p, u.ID))
	}
	writeJSON(w, http.StatusOK, out)
}

// detailsInput is the body of create and update requests.
type detailsInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	EventDate   string `json:"eventDate"`
}

func readDetails(w http.ResponseWriter, r *http.Request) (santa.Details, bool) {
	var in detailsInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid request body")
		return santa.Details{}, false
	}
	return santa.Details{Title: in.Title, Description: in.Description, EventDate: in.EventDate}, true
}

func (a *API) create(w http.ResponseWriter, r *http.Request, u santa.User) {
	d, ok := readDetails(w, r)
	if !ok {
		return
	}
	p, err := a.svc.Create(r.Context(), u, d)
	a.respond(w, p, u, err, http.StatusCreated)
}

func (a *API) update(w http.ResponseWriter, r *http.Request, u santa.User) {
	d, ok := readDetails(w, r)
	if !ok {
		return
	}
	p, err := a.svc.UpdateDetails(r.Context(), r.PathValue("id"), u.ID, d)
	a.respond(w, p, u, err, http.StatusOK)
}

func (a *API) get(w http.ResponseWriter, r *http.Request, u santa.User) {
	p, err := a.svc.Get(r.Context(), r.PathValue("id"))
	a.respond(w, p, u, err, http.StatusOK)
}

func (a *API) join(w http.ResponseWriter, r *http.Request, u santa.User) {
	p, err := a.svc.Join(r.Context(), r.PathValue("id"), u)
	a.respond(w, p, u, err, http.StatusOK)
}

func (a *API) leave(w http.ResponseWriter, r *http.Request, u santa.User) {
	p, err := a.svc.Leave(r.Context(), r.PathValue("id"), u.ID)
	a.respond(w, p, u, err, http.StatusOK)
}

func (a *API) draw(w http.ResponseWriter, r *http.Request, u santa.User) {
	p, err := a.svc.Draw(r.Context(), r.PathValue("id"), u.ID)
	a.respond(w, p, u, err, http.StatusOK)
}

func (a *API) redraw(w http.ResponseWriter, r *http.Request, u santa.User) {
	p, err := a.svc.Redraw(r.Context(), r.PathValue("id"), u.ID)
	a.respond(w, p, u, err, http.StatusOK)
}

// MatchView is one line of the organizer's table of the draw.
type MatchView struct {
	Giver    Person `json:"giver"`
	Receiver Person `json:"receiver"`
}

func (a *API) matches(w http.ResponseWriter, r *http.Request, u santa.User) {
	ms, err := a.svc.Matches(r.Context(), r.PathValue("id"), u.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]MatchView, 0, len(ms))
	for i := range ms {
		out = append(out, MatchView{Giver: person(ms[i].Giver), Receiver: person(ms[i].Receiver)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) removeMember(w http.ResponseWriter, r *http.Request, u santa.User) {
	p, err := a.svc.RemoveMember(r.Context(), r.PathValue("id"), u.ID, r.PathValue("member"))
	a.respond(w, p, u, err, http.StatusOK)
}

func (a *API) delete(w http.ResponseWriter, r *http.Request, u santa.User) {
	if err := a.svc.Delete(r.Context(), r.PathValue("id"), u.ID); err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) respond(w http.ResponseWriter, p *santa.Project, u santa.User, err error, status int) {
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, status, view(p, u.ID))
}

// statusFor maps domain errors to an HTTP status and a stable code the UI
// translates.
var statusFor = []struct {
	err    error
	status int
	code   string
}{
	{santa.ErrNotFound, http.StatusNotFound, "not_found"},
	{santa.ErrForbidden, http.StatusForbidden, "forbidden"},
	{santa.ErrInvalid, http.StatusBadRequest, "invalid"},
	{santa.ErrAlreadyDrawn, http.StatusConflict, "already_drawn"},
	{santa.ErrNotEnough, http.StatusConflict, "not_enough_members"},
	{santa.ErrOwnerCanLeave, http.StatusConflict, "owner_cannot_leave"},
	{santa.ErrNotMember, http.StatusNotFound, "not_member"},
	{santa.ErrNotDrawn, http.StatusConflict, "not_drawn"},
}

func (a *API) fail(w http.ResponseWriter, err error) {
	for _, s := range statusFor {
		if errors.Is(err, s.err) {
			writeError(w, s.status, s.code, s.err.Error())
			return
		}
	}
	a.log.Error("request failed", "err", err)
	writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client went away; nothing left to do
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{"error": msg, "code": code})
}
