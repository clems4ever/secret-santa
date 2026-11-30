package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"secretsanta/internal/santa"
)

var ctx = context.Background()

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

type fakeFS struct {
	files    map[string][]byte
	readErr  error
	writeErr error
}

func (f *fakeFS) ReadFile(name string) ([]byte, error) {
	if f.readErr != nil {
		return nil, f.readErr
	}
	if b, ok := f.files[name]; ok {
		return b, nil
	}
	return nil, os.ErrNotExist
}

func (f *fakeFS) WriteFile(name string, data []byte) error {
	if f.writeErr != nil {
		return f.writeErr
	}
	f.files[name] = data
	return nil
}

func project(id, member string, created time.Time) *santa.Project {
	return &santa.Project{ID: id, Title: id, OwnerID: member, Members: []santa.User{{ID: member}}, CreatedAt: created}
}

func TestMemoryCRUD(t *testing.T) {
	m := NewMemory()
	t0 := time.Unix(100, 0)
	if err := m.Create(ctx, project("1", "a", t0)); err != nil {
		t.Fatal(err)
	}
	if err := m.Create(ctx, project("1", "a", t0)); err == nil {
		t.Fatal("duplicate should fail")
	}
	check(m.Create(ctx, project("2", "a", t0.Add(time.Hour))))
	check(m.Create(ctx, project("3", "b", t0)))

	got, err := m.Get(ctx, "1")
	if err != nil || got.ID != "1" {
		t.Fatalf("get: %v %v", got, err)
	}
	got.Title = "mutated"
	if again, _ := m.Get(ctx, "1"); again.Title != "1" {
		t.Fatal("Get must return a copy")
	}
	if _, err = m.Get(ctx, "x"); !errors.Is(err, santa.ErrNotFound) {
		t.Fatal("expected not found")
	}

	list, _ := m.ListByMember(ctx, "a")
	if len(list) != 2 || list[0].ID != "2" {
		t.Fatalf("list should be newest first: %v", list)
	}

	up, err := m.Update(ctx, "1", func(p *santa.Project) error { p.Title = "new"; return nil })
	if err != nil || up.Title != "new" {
		t.Fatal("update failed")
	}
	if _, err := m.Update(ctx, "1", func(p *santa.Project) error { p.Title = "bad"; return errors.New("no") }); err == nil {
		t.Fatal("expected fn error")
	}
	if p, _ := m.Get(ctx, "1"); p.Title != "new" {
		t.Fatal("failed update must not persist")
	}
	if _, err := m.Update(ctx, "x", nil); !errors.Is(err, santa.ErrNotFound) {
		t.Fatal("expected not found")
	}
	if err := m.Delete(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(ctx, "1"); !errors.Is(err, santa.ErrNotFound) {
		t.Fatal("expected not found")
	}
}

func TestPersistence(t *testing.T) {
	fs := &fakeFS{files: map[string][]byte{}}
	m, err := Open(fs, "db.json")
	if err != nil {
		t.Fatal(err)
	}
	check(m.Create(ctx, project("1", "a", time.Unix(1, 0))))
	check(m.Create(ctx, project("2", "a", time.Unix(2, 0))))
	must(m.Update(ctx, "2", func(p *santa.Project) error { p.Title = "two"; return nil }))
	check(m.Delete(ctx, "1"))

	m2, err := Open(fs, "db.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m2.Get(ctx, "1"); err == nil {
		t.Fatal("deleted project came back")
	}
	if p, err := m2.Get(ctx, "2"); err != nil || p.Title != "two" {
		t.Fatalf("reload failed: %v %v", p, err)
	}
}

func TestPersistenceErrors(t *testing.T) {
	if _, err := Open(&fakeFS{readErr: errors.New("io")}, "x"); err == nil {
		t.Fatal("expected read error")
	}
	if _, err := Open(&fakeFS{files: map[string][]byte{"x": []byte("{bad")}}, "x"); err == nil {
		t.Fatal("expected parse error")
	}

	fs := &fakeFS{files: map[string][]byte{}}
	m, _ := Open(fs, "db.json")
	check(m.Create(ctx, project("1", "a", time.Unix(1, 0))))
	fs.writeErr = errors.New("disk full")
	if err := m.Create(ctx, project("2", "a", time.Unix(1, 0))); err == nil {
		t.Fatal("expected create error")
	}
	if _, err := m.Get(ctx, "2"); err == nil {
		t.Fatal("failed create must roll back")
	}
	if _, err := m.Update(ctx, "1", func(p *santa.Project) error { p.Title = "x"; return nil }); err == nil {
		t.Fatal("expected update error")
	}
	if p, _ := m.Get(ctx, "1"); p.Title != "1" {
		t.Fatal("failed update must roll back")
	}
	if err := m.Delete(ctx, "1"); err == nil {
		t.Fatal("expected delete error")
	}
	if _, err := m.Get(ctx, "1"); err != nil {
		t.Fatal("failed delete must roll back")
	}
}

func TestOSFileSystem(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "db.json")
	fs := OSFileSystem{}
	if err := fs.WriteFile(path, []byte("[]")); err != nil {
		t.Fatal(err)
	}
	if b, err := fs.ReadFile(path); err != nil || string(b) != "[]" {
		t.Fatalf("read back %q %v", b, err)
	}
	if err := fs.WriteFile(filepath.Join(dir, "missing", "db.json"), nil); err == nil {
		t.Fatal("expected error for missing dir")
	}
	m, err := Open(fs, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Create(ctx, project("1", "a", time.Unix(1, 0))); err != nil {
		t.Fatal(err)
	}
}
