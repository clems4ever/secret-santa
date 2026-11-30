package api

import (
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"secretsanta/internal/santa"
	"secretsanta/internal/store"
)

// bigGroup builds a server with n users (u0 is the organizer) who all joined
// project p1 through the API.
func bigGroup(t *testing.T, n int) (http.Handler, headerAuth) {
	t.Helper()
	auth := headerAuth{}
	for i := range n {
		id := fmt.Sprintf("u%d", i)
		auth[id] = santa.User{ID: id, Name: "Name " + id}
	}
	svc := santa.NewService(store.NewMemory(), func() string { return "p1" }, time.Now, rand.Shuffle)
	mux := http.NewServeMux()
	New(svc, auth, slog.New(slog.NewTextHandler(io.Discard, nil))).Routes(mux)
	if code := call(t, mux, "u0", "POST", "/api/projects", `{"title":"Big"}`, nil); code != 201 {
		t.Fatal(code)
	}
	for i := 1; i < n; i++ {
		if code := call(t, mux, fmt.Sprintf("u%d", i), "POST", "/api/projects/p1/join", "", nil); code != 200 {
			t.Fatal(code)
		}
	}
	return mux, auth
}

// matches asks every member, as themselves, who they gift.
func matches(t *testing.T, h http.Handler, auth headerAuth) map[string]string {
	t.Helper()
	out := map[string]string{}
	for id := range auth {
		var v ProjectView
		call(t, h, id, "GET", "/api/projects/p1", "", &v)
		if v.Giftee == nil {
			t.Fatalf("%s has no giftee", id)
		}
		out[id] = v.Giftee.ID
	}
	return out
}

func assertValid(t *testing.T, auth headerAuth, m map[string]string) {
	t.Helper()
	members := make([]santa.User, 0, len(auth))
	for _, u := range auth {
		members = append(members, u)
	}
	if err := santa.ValidateAssignments(members, m); err != nil {
		t.Fatalf("members see an invalid draw: %v", err)
	}
}

func TestEveryMemberSeesAValidMatch(t *testing.T) {
	for _, n := range []int{3, 4, 10, 40} {
		h, auth := bigGroup(t, n)
		var v ProjectView
		if code := call(t, h, "u0", "POST", "/api/projects/p1/draw", "", &v); code != 200 {
			t.Fatalf("draw = %d", code)
		}
		m := matches(t, h, auth)
		assertValid(t, auth, m)
		if v.Giftee == nil || v.Giftee.ID != m["u0"] {
			t.Fatal("draw response must include the organizer's own match")
		}
		// Names shown must match the person.
		var me ProjectView
		call(t, h, "u1", "GET", "/api/projects/p1", "", &me)
		if me.Giftee.Name != santa.PublicName("Name "+me.Giftee.ID) {
			t.Fatalf("giftee name mismatch: %+v", me.Giftee)
		}
	}
}

func TestMembersOnlySeeTheirOwnMatch(t *testing.T) {
	h, auth := bigGroup(t, 6)
	call(t, h, "u0", "POST", "/api/projects/p1/draw", "", nil)
	for id := range auth {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/projects/p1", http.NoBody)
		req.Header.Set("X-User", id)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		body := rec.Body.String()
		if strings.Count(body, `"giftee":{`) != 1 || strings.Contains(body, "assignments") {
			t.Fatalf("%s's response leaks matches: %s", id, body)
		}
	}
	var list []ProjectView
	call(t, h, "u3", "GET", "/api/projects", "", &list)
	if len(list) != 1 || list[0].Giftee == nil {
		t.Fatal("list should include own match")
	}
}

func TestRedrawEndpoint(t *testing.T) {
	h, auth := bigGroup(t, 5)
	if code := call(t, h, "u0", "POST", "/api/projects/p1/redraw", "", nil); code != 409 {
		t.Fatalf("redraw before draw = %d", code)
	}
	call(t, h, "u0", "POST", "/api/projects/p1/draw", "", nil)
	before := matches(t, h, auth)
	var errBody map[string]string
	if code := call(t, h, "u1", "POST", "/api/projects/p1/redraw", "", &errBody); code != 403 {
		t.Fatalf("member redraw = %d", code)
	}
	if code := call(t, h, "u9", "POST", "/api/projects/p1/redraw", "", nil); code != 401 {
		t.Fatalf("anonymous redraw = %d", code)
	}
	if fmt.Sprint(matches(t, h, auth)) != fmt.Sprint(before) {
		t.Fatal("rejected redraws must not change matches")
	}
	for range 20 {
		var v ProjectView
		if code := call(t, h, "u0", "POST", "/api/projects/p1/redraw", "", &v); code != 200 || v.DrawnAt == nil {
			t.Fatalf("redraw = %d", code)
		}
		after := matches(t, h, auth)
		assertValid(t, auth, after)
		if fmt.Sprint(after) == fmt.Sprint(before) {
			t.Fatal("redraw did not change matches")
		}
		before = after
	}
}

func TestOrganizerDeletesGroupForEveryone(t *testing.T) {
	h, auth := bigGroup(t, 4)
	call(t, h, "u0", "POST", "/api/projects/p1/draw", "", nil)
	for _, u := range []string{"u1", "u3"} {
		if code := call(t, h, u, "DELETE", "/api/projects/p1", "", nil); code != 403 {
			t.Fatalf("member delete = %d", code)
		}
	}
	if code := call(t, h, "u9", "DELETE", "/api/projects/p1", "", nil); code != 401 {
		t.Fatalf("anonymous delete = %d", code)
	}
	if code := call(t, h, "u0", "DELETE", "/api/projects/p1", "", nil); code != 204 {
		t.Fatalf("organizer delete after draw = %d", code)
	}
	for id := range auth {
		if code := call(t, h, id, "GET", "/api/projects/p1", "", nil); code != 404 {
			t.Fatalf("%s still sees the group: %d", id, code)
		}
		var list []ProjectView
		call(t, h, id, "GET", "/api/projects", "", &list)
		if len(list) != 0 {
			t.Fatalf("%s still lists the group", id)
		}
	}
	for _, path := range []string{"join", "leave", "draw", "redraw"} {
		if code := call(t, h, "u0", "POST", "/api/projects/p1/"+path, "", nil); code != 404 {
			t.Fatalf("%s on deleted group = %d", path, code)
		}
	}
	if code := call(t, h, "u0", "DELETE", "/api/projects/p1", "", nil); code != 404 {
		t.Fatalf("second delete = %d", code)
	}
}

func TestEachMemberGivesOneGiftAndIsGiftedOnce(t *testing.T) {
	// Seen from each member's own screen: everybody has someone to gift and,
	// tallied across all members, nobody is gifted twice. Checked after the
	// draw and after several redraws.
	h, auth := bigGroup(t, 12)
	call(t, h, "u0", "POST", "/api/projects/p1/draw", "", nil)
	for round := range 6 {
		gifted := map[string]int{}
		for id := range auth {
			var v ProjectView
			call(t, h, id, "GET", "/api/projects/p1", "", &v)
			if v.Giftee == nil {
				t.Fatalf("round %d: %s has nobody to gift", round, id)
			}
			if v.Giftee.ID == id {
				t.Fatalf("round %d: %s gifts themselves", round, id)
			}
			gifted[v.Giftee.ID]++
		}
		for id := range auth {
			if gifted[id] != 1 {
				t.Fatalf("round %d: %s is gifted %d times: %v", round, id, gifted[id], gifted)
			}
		}
		call(t, h, "u0", "POST", "/api/projects/p1/redraw", "", nil)
	}
}

func TestOrganizerMatchesTable(t *testing.T) {
	h, auth := bigGroup(t, 6)
	if code := call(t, h, "u0", "GET", "/api/projects/p1/matches", "", nil); code != http.StatusConflict {
		t.Fatalf("before the draw = %d", code)
	}
	call(t, h, "u0", "POST", "/api/projects/p1/draw", "", nil)
	for round := range 3 {
		var table []MatchView
		if code := call(t, h, "u0", "GET", "/api/projects/p1/matches", "", &table); code != http.StatusOK {
			t.Fatalf("organizer = %d", code)
		}
		if len(table) != len(auth) {
			t.Fatalf("round %d: %d rows for %d members", round, len(table), len(auth))
		}
		// The table must agree with what each member sees as their own match.
		own := matches(t, h, auth)
		gifted := map[string]int{}
		for _, row := range table {
			if own[row.Giver.ID] != row.Receiver.ID {
				t.Fatalf("round %d: table says %s gifts %s, member sees %s", round, row.Giver.ID, row.Receiver.ID, own[row.Giver.ID])
			}
			if row.Giver.Name != santa.PublicName("Name "+row.Giver.ID) {
				t.Fatalf("names must be first name + initial: %+v", row.Giver)
			}
			gifted[row.Receiver.ID]++
		}
		for id := range auth {
			if gifted[id] != 1 {
				t.Fatalf("round %d: %s gifted %d times in the table", round, id, gifted[id])
			}
		}
		call(t, h, "u0", "POST", "/api/projects/p1/redraw", "", nil)
	}
	var body map[string]string
	if code := call(t, h, "u1", "GET", "/api/projects/p1/matches", "", &body); code != http.StatusForbidden || body["code"] != "forbidden" {
		t.Fatalf("member = %d %v", code, body)
	}
	if code := call(t, h, "", "GET", "/api/projects/p1/matches", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", code)
	}
	if code := call(t, h, "u0", "GET", "/api/projects/zz/matches", "", nil); code != http.StatusNotFound {
		t.Fatalf("missing = %d", code)
	}
}

func TestMatchesStoreFailure(t *testing.T) {
	if code := call(t, newServer(brokenStore{}), "a", "GET", "/api/projects/x/matches", "", nil); code != http.StatusInternalServerError {
		t.Fatalf("code = %d", code)
	}
}
