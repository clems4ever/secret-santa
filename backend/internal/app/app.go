// Package app wires the server together. Both the production and the
// development entry points build on it, injecting their own identity provider.
package app

import (
	"context"
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"secretsanta/internal/api"
	"secretsanta/internal/auth"
	"secretsanta/internal/santa"
	"secretsanta/internal/store"
)

// Config holds runtime settings.
type Config struct {
	Addr               string
	PublicURL          string
	StaticDir          string
	DataFile           string
	SessionKey         []byte
	GoogleClientID     string
	GoogleClientSecret string
	// DefaultLanguage is the UI language for people who haven't picked one.
	DefaultLanguage string
}

// Languages the UI is translated into.
var Languages = []string{"en", "fr"}

// LoadConfig reads settings from environment variables, then command-line
// flags, which take precedence.
func LoadConfig(args []string, getenv func(string) string) (Config, error) {
	c, err := ConfigFromEnv(getenv)
	if err != nil {
		return c, err
	}
	flags := flag.NewFlagSet("secret-santa", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&c.DefaultLanguage, "default-language", c.DefaultLanguage,
		"default UI language: "+strings.Join(Languages, " or ")+" (env DEFAULT_LANGUAGE)")
	flags.StringVar(&c.Addr, "addr", c.Addr, "listen address (env ADDR)")
	if err := flags.Parse(args); err != nil {
		return c, fmt.Errorf("%w\nflags:\n  --default-language en|fr\n  --addr host:port", err)
	}
	if !slices.Contains(Languages, c.DefaultLanguage) {
		return c, fmt.Errorf("unsupported default language %q (use %s)", c.DefaultLanguage, strings.Join(Languages, " or "))
	}
	return c, nil
}

// ConfigFromEnv reads settings from environment variables.
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	c := Config{
		Addr:               getenv("ADDR"),
		PublicURL:          getenv("PUBLIC_URL"),
		StaticDir:          getenv("STATIC_DIR"),
		DataFile:           getenv("DATA_FILE"),
		GoogleClientID:     getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: getenv("GOOGLE_CLIENT_SECRET"),
		DefaultLanguage:    strings.ToLower(getenv("DEFAULT_LANGUAGE")),
	}
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if c.DefaultLanguage == "" {
		c.DefaultLanguage = "en"
	}
	if secret := getenv("SESSION_SECRET"); secret != "" {
		if len(secret) < 32 {
			return c, errors.New("SESSION_SECRET must be at least 32 characters")
		}
		c.SessionKey = []byte(secret)
	}
	return c, nil
}

// Deps are the injectable collaborators of the server.
type Deps struct {
	Provider auth.Provider
	Store    santa.Store // optional; built from Config.DataFile when nil
	Now      func() time.Time
	NewID    func() string
	Shuffle  santa.Shuffler
	Logger   *slog.Logger
	// Mount lets an entry point register extra routes (e.g. a dev-only
	// sign-in page).
	Mount func(mux *http.ServeMux)
}

// DefaultDeps returns production collaborators for everything but the
// identity provider.
func DefaultDeps(p auth.Provider) Deps {
	return Deps{
		Provider: p,
		Now:      time.Now,
		NewID:    newID,
		Shuffle:  rand.Shuffle,
		Logger:   slog.New(slog.NewTextHandler(os.Stderr, nil)),
	}
}

// newID returns a random, URL-friendly project ID with 80 bits of entropy.
func newID() string {
	return strings.ToLower(crand.Text())[:16]
}

// NewHandler builds the complete HTTP handler.
func NewHandler(cfg *Config, d Deps) (http.Handler, error) {
	if d.Store == nil {
		if cfg.DataFile == "" {
			d.Store = store.NewMemory()
		} else {
			s, err := store.Open(store.OSFileSystem{}, cfg.DataFile)
			if err != nil {
				return nil, fmt.Errorf("open data file: %w", err)
			}
			d.Store = s
		}
	}
	key := cfg.SessionKey
	if len(key) == 0 {
		d.Logger.Warn("SESSION_SECRET not set; sessions will not survive restarts")
		key = []byte(auth.RandomToken(32))
	}
	secure := strings.HasPrefix(cfg.PublicURL, "https://")
	sessions := auth.NewSessions(key, 30*24*time.Hour, d.Now, secure)
	svc := santa.NewService(d.Store, d.NewID, d.Now, d.Shuffle)

	mux := http.NewServeMux()
	api.New(svc, sessions, d.Logger).Routes(mux)
	(&auth.Flow{Provider: d.Provider, Sessions: sessions, PublicURL: cfg.PublicURL, NewState: func() string { return auth.RandomToken(16) }}).Routes(mux)
	publicConfig, _ := json.Marshal(map[string]string{"defaultLanguage": cfg.DefaultLanguage})
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(publicConfig)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	if d.Mount != nil {
		d.Mount(mux)
	}
	if cfg.StaticDir != "" {
		spa, err := SPA(cfg.StaticDir)
		if err != nil {
			return nil, fmt.Errorf("static files: %w", err)
		}
		mux.Handle("GET /", spa)
	}
	return securityHeaders(mux), nil
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		h.ServeHTTP(w, r)
	})
}

// SPA serves static files from dir, falling back to index.html so client-side
// routes work on reload. Files are read through an os.Root, which cannot
// escape dir (no "..", no symlinks out).
func SPA(dir string) (http.Handler, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	fsys := root.FS()
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		if strings.HasPrefix(clean, "/api/") || strings.HasPrefix(clean, "/auth/") {
			http.NotFound(w, r)
			return
		}
		if info, err := fs.Stat(fsys, strings.TrimPrefix(clean, "/")); err == nil && !info.IsDir() {
			if strings.HasPrefix(clean, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, fsys, "index.html")
	}), nil
}

// Serve runs the handler on l until ctx is canceled, then shuts down.
func Serve(ctx context.Context, l net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(l) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shut)
	}
}
