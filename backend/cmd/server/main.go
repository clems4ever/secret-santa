// Command server is the production Secret Santa server using Google sign-in.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"secretsanta/internal/app"
	"secretsanta/internal/auth"
)

func main() {
	if err := runUntilSignal(); err != nil {
		log.Fatal(err)
	}
}

// runUntilSignal serves until SIGINT/SIGTERM, then shuts down gracefully.
func runUntilSignal() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, os.Args[1:], os.Getenv, net.Listen)
}

func run(ctx context.Context, args []string, getenv func(string) string, listen func(network, addr string) (net.Listener, error)) error {
	cfg, err := app.LoadConfig(args, getenv)
	if err != nil {
		return err
	}
	if cfg.GoogleClientID == "" || cfg.GoogleClientSecret == "" {
		return errors.New("GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET are required")
	}
	google := auth.NewGoogle(cfg.GoogleClientID, cfg.GoogleClientSecret, &http.Client{Timeout: 10 * time.Second})
	h, err := app.NewHandler(&cfg, app.DefaultDeps(google))
	if err != nil {
		return err
	}
	l, err := listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	log.Printf("Secret Santa listening on %s", l.Addr())
	return app.Serve(ctx, l, h)
}
