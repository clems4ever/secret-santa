package santa_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"secretsanta/internal/santa"
	"secretsanta/internal/store"
)

var (
	ctx   = context.Background()
	alice = santa.User{ID: "a", Name: "Alice"}
	bob   = santa.User{ID: "b", Name: "Bob"}
	carol = santa.User{ID: "c", Name: "Carol"}
	dan   = santa.User{ID: "d", Name: "Dan"}
	fixed = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
)

func reverse(n int, swap func(i, j int)) {
	for i := 0; i < n/2; i++ {
		swap(i, n-1-i)
	}
}

func newService(t *testing.T) *santa.Service {
	t.Helper()
	n := 0
	ids := func() string { n++; return fmt.Sprintf("p%d", n) }
	return santa.NewService(store.NewMemory(), ids, func() time.Time { return fixed }, reverse)
}

func TestCreate(t *testing.T) {
	s := newService(t)
	p, err := s.Create(ctx, alice, "  Office party ", " fun ")
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "p1" || p.Title != "Office party" || p.Description != "fun" || p.OwnerID != "a" || !p.CreatedAt.Equal(fixed) {
		t.Fatalf("unexpected project %+v", p)
	}
	if !p.IsMember("a") || p.Drawn() {
		t.Fatal("owner should be member and project not drawn")
	}
	for _, tc := range []struct{ title, desc string }{
		{"", "x"},
		{"   ", ""},
		{strings.Repeat("x", santa.MaxTitleLen+1), ""},
		{"ok", strings.Repeat("x", santa.MaxDescriptionLen+1)},
	} {
		if _, err := s.Create(ctx, alice, tc.title, tc.desc); !errors.Is(err, santa.ErrInvalid) {
			t.Errorf("Create(%q) err = %v", tc.title, err)
		}
	}
}

type failingStore struct{ santa.Store }

func (failingStore) Create(context.Context, *santa.Project) error { return errors.New("disk full") }

func TestCreateStoreError(t *testing.T) {
	s := santa.NewService(failingStore{}, func() string { return "x" }, time.Now, reverse)
	if _, err := s.Create(ctx, alice, "t", ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestJoinLeaveRemove(t *testing.T) {
	s := newService(t)
	p, _ := s.Create(ctx, alice, "Party", "")
	if _, err := s.Join(ctx, p.ID, bob); err != nil {
		t.Fatal(err)
	}
	renamed := bob
	renamed.Name = "Bobby"
	p, err := s.Join(ctx, p.ID, renamed)
	if err != nil || len(p.Members) != 2 || p.Members[1].Name != "Bobby" {
		t.Fatalf("rejoin should refresh profile: %+v %v", p, err)
	}
	if m, ok := p.Member("b"); !ok || m.Name != "Bobby" {
		t.Fatal("Member lookup failed")
	}
	if _, ok := p.Member("zzz"); ok {
		t.Fatal("unexpected member")
	}
	if _, err := s.Leave(ctx, p.ID, "a"); !errors.Is(err, santa.ErrOwnerCanLeave) {
		t.Fatalf("owner leave err = %v", err)
	}
	if _, err := s.Leave(ctx, p.ID, "zzz"); !errors.Is(err, santa.ErrNotMember) {
		t.Fatalf("non-member leave err = %v", err)
	}
	if p, err = s.Leave(ctx, p.ID, "b"); err != nil || p.IsMember("b") {
		t.Fatalf("leave failed: %v", err)
	}
	s.Join(ctx, p.ID, carol)
	if _, err := s.RemoveMember(ctx, p.ID, "c", "a"); !errors.Is(err, santa.ErrForbidden) {
		t.Fatalf("non-owner remove err = %v", err)
	}
	if _, err := s.RemoveMember(ctx, p.ID, "a", "a"); !errors.Is(err, santa.ErrOwnerCanLeave) {
		t.Fatalf("remove owner err = %v", err)
	}
	if p, err = s.RemoveMember(ctx, p.ID, "a", "c"); err != nil || p.IsMember("c") {
		t.Fatalf("remove failed: %v", err)
	}
	if _, err := s.Join(ctx, "missing", bob); !errors.Is(err, santa.ErrNotFound) {
		t.Fatalf("join missing err = %v", err)
	}
}

func TestDraw(t *testing.T) {
	s := newService(t)
	p, _ := s.Create(ctx, alice, "Party", "")
	s.Join(ctx, p.ID, bob)
	if _, err := s.Draw(ctx, p.ID, "a"); !errors.Is(err, santa.ErrNotEnough) {
		t.Fatalf("too few err = %v", err)
	}
	s.Join(ctx, p.ID, carol)
	s.Join(ctx, p.ID, dan)
	if _, err := s.Draw(ctx, p.ID, "b"); !errors.Is(err, santa.ErrForbidden) {
		t.Fatalf("non-owner draw err = %v", err)
	}
	p, err := s.Draw(ctx, p.ID, "a")
	if err != nil {
		t.Fatal(err)
	}
	// reverse shuffle: order d,c,b,a -> d->c, c->b, b->a, a->d
	want := map[string]string{"d": "c", "c": "b", "b": "a", "a": "d"}
	for k, v := range want {
		if p.Assignments[k] != v {
			t.Fatalf("assignments = %v, want %v", p.Assignments, want)
		}
	}
	if !p.Drawn() || !p.DrawnAt.Equal(fixed) {
		t.Fatal("drawnAt not set")
	}
	if _, err := s.Draw(ctx, p.ID, "a"); !errors.Is(err, santa.ErrAlreadyDrawn) {
		t.Fatalf("redraw err = %v", err)
	}
	if _, err := s.Join(ctx, p.ID, santa.User{ID: "e"}); !errors.Is(err, santa.ErrAlreadyDrawn) {
		t.Fatalf("late join err = %v", err)
	}
	if _, err := s.Join(ctx, p.ID, bob); err != nil {
		t.Fatalf("existing member re-join after draw should succeed: %v", err)
	}
	if _, err := s.Leave(ctx, p.ID, "b"); !errors.Is(err, santa.ErrAlreadyDrawn) {
		t.Fatalf("leave after draw err = %v", err)
	}
}

func TestDrawIsAlwaysDerangement(t *testing.T) {
	members := []santa.User{alice, bob, carol, dan, {ID: "e"}, {ID: "f"}}
	for seed := 0; seed < 50; seed++ {
		k := seed
		shuffle := func(n int, swap func(i, j int)) {
			for i := n - 1; i > 0; i-- {
				k = (k*1103515245 + 12345) & 0x7fffffff
				swap(i, k%(i+1))
			}
		}
		s := santa.NewService(store.NewMemory(), func() string { return "p" }, time.Now, shuffle)
		p, _ := s.Create(ctx, alice, "t", "")
		for _, m := range members[1:] {
			s.Join(ctx, p.ID, m)
		}
		p, err := s.Draw(ctx, p.ID, "a")
		if err != nil {
			t.Fatal(err)
		}
		received := map[string]bool{}
		for giver, to := range p.Assignments {
			if giver == to {
				t.Fatalf("%s drew themselves", giver)
			}
			received[to] = true
		}
		if len(received) != len(members) || len(p.Assignments) != len(members) {
			t.Fatalf("not a permutation: %v", p.Assignments)
		}
	}
}

func TestDeleteAndList(t *testing.T) {
	s := newService(t)
	p, _ := s.Create(ctx, alice, "Party", "")
	if _, err := s.Get(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListFor(ctx, "a"); len(list) != 1 {
		t.Fatalf("list = %v", list)
	}
	if err := s.Delete(ctx, p.ID, "b"); !errors.Is(err, santa.ErrForbidden) {
		t.Fatalf("delete by other err = %v", err)
	}
	if err := s.Delete(ctx, "nope", "a"); !errors.Is(err, santa.ErrNotFound) {
		t.Fatalf("delete missing err = %v", err)
	}
	if err := s.Delete(ctx, p.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListFor(ctx, "a"); len(list) != 0 {
		t.Fatal("expected empty list")
	}
}

func TestClone(t *testing.T) {
	now := fixed
	p := &santa.Project{Members: []santa.User{alice}, Assignments: map[string]string{"a": "b"}, DrawnAt: &now}
	c := p.Clone()
	c.Members[0].Name = "x"
	c.Assignments["a"] = "z"
	*c.DrawnAt = time.Time{}
	if p.Members[0].Name != "Alice" || p.Assignments["a"] != "b" || !p.DrawnAt.Equal(fixed) {
		t.Fatal("clone shares state")
	}
}
