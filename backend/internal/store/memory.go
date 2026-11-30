// Package store provides a Store implementation kept in memory and optionally
// persisted to a JSON file.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"secretsanta/internal/santa"
)

// FileSystem abstracts the file operations used for persistence.
type FileSystem interface {
	ReadFile(name string) ([]byte, error)
	WriteFile(name string, data []byte) error
}

// OSFileSystem writes files atomically via a temp file and rename.
type OSFileSystem struct{}

// ReadFile reads a file from disk.
func (OSFileSystem) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(name) //nolint:gosec // G304: the operator-configured DATA_FILE, not user input
}

// WriteFile writes a file atomically.
func (OSFileSystem) WriteFile(name string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".santa-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // no-op once renamed
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

// Memory is a thread-safe Store. When path is non-empty every change is
// written to it.
type Memory struct {
	mu       sync.RWMutex
	projects map[string]*santa.Project
	fs       FileSystem
	path     string
}

// NewMemory creates a store that keeps everything in memory only.
func NewMemory() *Memory {
	return &Memory{projects: map[string]*santa.Project{}}
}

// Open creates a store backed by the JSON file at path, loading it if present.
func Open(fs FileSystem, path string) (*Memory, error) {
	m := NewMemory()
	m.fs, m.path = fs, path
	data, err := fs.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	var list []*santa.Project
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	for _, p := range list {
		m.projects[p.ID] = p
	}
	return m, nil
}

// persist must be called with the write lock held.
func (m *Memory) persist() error {
	if m.path == "" {
		return nil
	}
	list := make([]*santa.Project, 0, len(m.projects))
	for _, p := range m.projects {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	data, _ := json.Marshal(list) // projects always marshal
	return m.fs.WriteFile(m.path, data)
}

// Create stores a new project.
func (m *Memory) Create(_ context.Context, p *santa.Project) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.projects[p.ID]; ok {
		return errors.New("duplicate project id")
	}
	m.projects[p.ID] = p.Clone()
	if err := m.persist(); err != nil {
		delete(m.projects, p.ID)
		return err
	}
	return nil
}

// Get returns a copy of a project.
func (m *Memory) Get(_ context.Context, id string) (*santa.Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.projects[id]
	if !ok {
		return nil, santa.ErrNotFound
	}
	return p.Clone(), nil
}

// Update applies fn atomically.
func (m *Memory) Update(_ context.Context, id string, fn func(*santa.Project) error) (*santa.Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.projects[id]
	if !ok {
		return nil, santa.ErrNotFound
	}
	next := old.Clone()
	if err := fn(next); err != nil {
		return nil, err
	}
	m.projects[id] = next
	if err := m.persist(); err != nil {
		m.projects[id] = old
		return nil, err
	}
	return next.Clone(), nil
}

// Delete removes a project.
func (m *Memory) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.projects[id]
	if !ok {
		return santa.ErrNotFound
	}
	delete(m.projects, id)
	if err := m.persist(); err != nil {
		m.projects[id] = old
		return err
	}
	return nil
}

// ListByMember returns the user's projects, newest first.
func (m *Memory) ListByMember(_ context.Context, userID string) ([]*santa.Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []*santa.Project{}
	for _, p := range m.projects {
		if p.IsMember(userID) {
			out = append(out, p.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
