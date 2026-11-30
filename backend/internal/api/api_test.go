package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"secretsanta/internal/santa"
	"secretsanta/internal/store"
)

// headerAuth is a test double that trusts an X-User header.
type headerAuth map[string]santa.User

func (h headerAuth) User(r *http.Request) (santa.User, bool) {
	u, ok := h[r.Header.Get("X-User")]
	return u, ok
}

var users = headerAuth{
	"a": {ID: "a", Name: "Alice", Email: "a@x"},
	"b": {ID: "b", Name: "Bob"},
	"c": {ID: "c", Name: "Carol"},
	"d": {ID: "d", Name: "Dan"},
}

func noShuffle(int, func(i, j int)) {}

func newServer(st santa.Store) http.Handler {
	svc := santa.NewService(st, func() string { return "p1" }, func() time.Time { return time.Unix(0, 0) }, noShuffle)
	mux := http.NewServeMux()
	New(svc, users, slog.New(slog.NewTextHandler(io.Discard, nil))).Routes(mux)
	return mux
}

func call(t *testing.T, h http.Handler, user, method, path, body string, out any) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("X-User", user)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: decode %q: %v", method, path, rec.Body.String(), err)
		}
	}
	return rec.Code
}

func TestFullJourney(t *testing.T) {
	h := newServer(store.NewMemory())

	var anonymous *santa.User
	if code := call(t, h, "", "GET", "/api/me", "", &anonymous); code != 200 || anonymous != nil {
		t.Fatalf("signed-out /api/me = %d %v, want 200 null", code, anonymous)
	}
	if code := call(t, h, "", "GET", "/api/projects", "", nil); code != 401 {
		t.Fatalf("anonymous = %d", code)
	}
	var me santa.User
	call(t, h, "a", "GET", "/api/me", "", &me)
	if me.Email != "a@x" {
		t.Fatal("me failed")
	}

	var v ProjectView
	if code := call(t, h, "a", "POST", "/api/projects", `{"title":"Office","description":"Budget 20€"}`, &v); code != 201 {
		t.Fatalf("create = %d", code)
	}
	if v.ID != "p1" || !v.IsOwner || !v.IsMember || v.Owner.Name != "Alice" || len(v.Members) != 1 {
		t.Fatalf("view = %+v", v)
	}

	call(t, h, "b", "GET", "/api/projects/p1", "", &v)
	if v.IsMember || v.IsOwner || v.Title != "Office" {
		t.Fatalf("outsider view = %+v", v)
	}
	for _, u := range []string{"b", "c", "d"} {
		if code := call(t, h, u, "POST", "/api/projects/p1/join", "", &v); code != 200 {
			t.Fatalf("join %s = %d", u, code)
		}
	}
	var errBody map[string]string
	if code := call(t, h, "b", "POST", "/api/projects/p1/draw", "", &errBody); code != 403 || errBody["error"] == "" {
		t.Fatalf("non-owner draw = %d %v", code, errBody)
	}
	call(t, h, "d", "POST", "/api/projects/p1/leave", "", &v)
	if v.IsMember || len(v.Members) != 3 {
		t.Fatal("leave failed")
	}
	call(t, h, "d", "POST", "/api/projects/p1/join", "", nil)
	call(t, h, "a", "DELETE", "/api/projects/p1/members/d", "", &v)
	if len(v.Members) != 3 {
		t.Fatal("remove failed")
	}
	if v.Giftee != nil {
		t.Fatal("giftee before draw")
	}

	if code := call(t, h, "a", "POST", "/api/projects/p1/draw", "", &v); code != 200 || v.DrawnAt == nil {
		t.Fatalf("draw = %d", code)
	}
	// noShuffle: a->b, b->c, c->a
	for giver, want := range map[string]string{"a": "Bob", "b": "Carol", "c": "Alice"} {
		call(t, h, giver, "GET", "/api/projects/p1", "", &v)
		if v.Giftee == nil || v.Giftee.Name != want {
			t.Fatalf("%s giftee = %+v, want %s", giver, v.Giftee, want)
		}
	}
	call(t, h, "d", "GET", "/api/projects/p1", "", &v)
	if v.Giftee != nil {
		t.Fatal("outsider must not see a giftee")
	}
	raw := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/projects/p1", http.NoBody)
	req.Header.Set("X-User", "b")
	h.ServeHTTP(raw, req)
	if strings.Contains(raw.Body.String(), "assignments") {
		t.Fatal("assignments leaked")
	}
	if code := call(t, h, "a", "POST", "/api/projects/p1/draw", "", nil); code != 409 {
		t.Fatalf("redraw = %d", code)
	}

	var list []ProjectView
	call(t, h, "b", "GET", "/api/projects", "", &list)
	if len(list) != 1 || list[0].Giftee.Name != "Carol" {
		t.Fatalf("list = %+v", list)
	}
	if code := call(t, h, "b", "DELETE", "/api/projects/p1", "", nil); code != 403 {
		t.Fatalf("non-owner delete = %d", code)
	}
	if code := call(t, h, "a", "DELETE", "/api/projects/p1", "", nil); code != 204 {
		t.Fatalf("delete = %d", code)
	}
	if code := call(t, h, "a", "GET", "/api/projects/p1", "", nil); code != 404 {
		t.Fatalf("get deleted = %d", code)
	}
}

func TestErrorMapping(t *testing.T) {
	h := newServer(store.NewMemory())
	if code := call(t, h, "a", "POST", "/api/projects", `nope`, nil); code != 400 {
		t.Fatalf("bad json = %d", code)
	}
	if code := call(t, h, "a", "POST", "/api/projects", `{"title":""}`, nil); code != 400 {
		t.Fatalf("empty title = %d", code)
	}
	call(t, h, "a", "POST", "/api/projects", `{"title":"x"}`, nil)
	for _, tc := range []struct {
		user, method, path string
		want               int
	}{
		{"a", "POST", "/api/projects/p1/draw", 409},
		{"a", "POST", "/api/projects/p1/leave", 409},
		{"b", "POST", "/api/projects/p1/leave", 404},
		{"a", "DELETE", "/api/projects/p1/members/zz", 404},
		{"a", "POST", "/api/projects/missing/join", 404},
	} {
		if code := call(t, h, tc.user, tc.method, tc.path, "", nil); code != tc.want {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, code, tc.want)
		}
	}
}

type brokenStore struct{ santa.Store }

func (brokenStore) ListByMember(context.Context, string) ([]*santa.Project, error) {
	return nil, errors.New("db down")
}
func (brokenStore) Get(context.Context, string) (*santa.Project, error) {
	return nil, errors.New("db down")
}

func TestInternalErrors(t *testing.T) {
	h := newServer(brokenStore{})
	var body map[string]string
	if code := call(t, h, "a", "GET", "/api/projects", "", &body); code != 500 || body["error"] != "something went wrong" {
		t.Fatalf("list = %d %v", code, body)
	}
	if code := call(t, h, "a", "DELETE", "/api/projects/x", "", nil); code != 500 {
		t.Fatalf("delete = %d", code)
	}
}

func TestErrorsCarryStableCodes(t *testing.T) {
	h := newServer(store.NewMemory())
	var body map[string]string
	call(t, h, "", "GET", "/api/projects", "", &body)
	if body["code"] != "unauthenticated" {
		t.Fatalf("401 body = %v", body)
	}
	call(t, h, "a", "POST", "/api/projects", "nope", &body)
	if body["code"] != "bad_request" {
		t.Fatalf("400 body = %v", body)
	}
	call(t, h, "a", "POST", "/api/projects", `{"title":"x"}`, nil)
	for path, code := range map[string]string{
		"/api/projects/p1/draw":   "not_enough_members",
		"/api/projects/p1/redraw": "not_drawn",
		"/api/projects/p1/leave":  "owner_cannot_leave",
		"/api/projects/zz/join":   "not_found",
	} {
		body = nil
		call(t, h, "a", "POST", path, "", &body)
		if body["code"] != code || body["error"] == "" {
			t.Errorf("%s body = %v, want code %s", path, body, code)
		}
	}
	call(t, h, "b", "POST", "/api/projects/p1/draw", "", &body)
	if body["code"] != "forbidden" {
		t.Errorf("forbidden body = %v", body)
	}
	call(t, newServer(brokenStore{}), "a", "GET", "/api/projects", "", &body)
	if body["code"] != "internal" {
		t.Errorf("500 body = %v", body)
	}
}

func TestEventDateAndEditing(t *testing.T) {
	h := newServer(store.NewMemory())
	var v ProjectView
	if code := call(t, h, "a", "POST", "/api/projects", `{"title":"Party","eventDate":"2026-12-19"}`, &v); code != 201 || v.EventDate == nil || *v.EventDate != "2026-12-19" {
		t.Fatalf("create = %d %+v", code, v)
	}
	raw := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/projects/p1", http.NoBody)
	req.Header.Set("X-User", "b")
	h.ServeHTTP(raw, req)
	if !strings.Contains(raw.Body.String(), `"eventDate":"2026-12-19"`) {
		t.Fatalf("non-members see the date too: %s", raw.Body.String())
	}
	var body map[string]string
	if code := call(t, h, "a", "POST", "/api/projects", `{"title":"Bad","eventDate":"31/12/2026"}`, &body); code != 400 || body["code"] != "invalid" {
		t.Fatalf("bad date = %d %v", code, body)
	}

	if code := call(t, h, "a", "PATCH", "/api/projects/p1", `{"title":"Renamed","description":"Bring snacks","eventDate":""}`, &v); code != 200 {
		t.Fatalf("update = %d", code)
	}
	if v.Title != "Renamed" || v.Description != "Bring snacks" || v.EventDate != nil {
		t.Fatalf("updated view = %+v", v)
	}
	call(t, h, "b", "POST", "/api/projects/p1/join", "", nil)
	for _, tc := range []struct {
		user, body string
		want       int
	}{
		{"b", `{"title":"Mine now"}`, 403},
		{"", `{"title":"x"}`, 401},
		{"a", `nope`, 400},
		{"a", `{"title":""}`, 400},
	} {
		if code := call(t, h, tc.user, "PATCH", "/api/projects/p1", tc.body, nil); code != tc.want {
			t.Errorf("PATCH as %q %s = %d, want %d", tc.user, tc.body, code, tc.want)
		}
	}
	if code := call(t, h, "a", "PATCH", "/api/projects/zz", `{"title":"x"}`, nil); code != 404 {
		t.Errorf("PATCH missing = %d", code)
	}
	if code := call(t, h, "a", "POST", "/api/projects", `nope`, nil); code != 400 {
		t.Errorf("create bad body = %d", code)
	}
}

func TestOthersOnlySeeFirstNameAndInitial(t *testing.T) {
	auth := headerAuth{
		"a": {ID: "a", Name: "Alice Martin", Email: "alice@example.com"},
		"b": {ID: "b", Name: "Bob Chen", Email: "bob@example.com"},
		"c": {ID: "c", Name: "carla.gomez@example.com", Email: "carla.gomez@example.com"},
	}
	svc := santa.NewService(store.NewMemory(), func() string { return "p1" }, time.Now, noShuffle)
	h := http.NewServeMux()
	New(svc, auth, slog.New(slog.NewTextHandler(io.Discard, nil))).Routes(h)
	call(t, h, "a", "POST", "/api/projects", `{"title":"Party"}`, nil)
	call(t, h, "b", "POST", "/api/projects/p1/join", "", nil)
	call(t, h, "c", "POST", "/api/projects/p1/join", "", nil)
	call(t, h, "a", "POST", "/api/projects/p1/draw", "", nil)

	for _, viewer := range []string{"a", "b", "c"} {
		for _, path := range []string{"/api/projects/p1", "/api/projects"} {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
			req.Header.Set("X-User", viewer)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			body := rec.Body.String()
			for _, secret := range []string{"Martin", "Chen", "@example.com", "gomez", "Gomez"} {
				if strings.Contains(body, secret) {
					t.Fatalf("%s's %s response leaks %q: %s", viewer, path, secret, body)
				}
			}
		}
	}
	var v ProjectView
	call(t, h, "b", "GET", "/api/projects/p1", "", &v)
	names := []string{}
	for _, m := range v.Members {
		names = append(names, m.Name)
	}
	if strings.Join(names, ",") != "Alice M.,Bob C.,Carla G." || v.Owner.Name != "Alice M." || v.Giftee.Name != "Carla G." {
		t.Fatalf("names = %v, owner %q, giftee %+v", names, v.Owner.Name, v.Giftee)
	}
	// People still see their own full profile.
	var me santa.User
	call(t, h, "b", "GET", "/api/me", "", &me)
	if me.Name != "Bob Chen" || me.Email != "bob@example.com" {
		t.Fatalf("me = %+v", me)
	}
}
