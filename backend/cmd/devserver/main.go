// Command devserver runs Secret Santa with a simulated Google sign-in so you
// can switch between test accounts. It is never part of the production build.
package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"secretsanta/internal/app"
	"secretsanta/internal/fakegoogle"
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
	fake := fakegoogle.New(fakegoogle.DefaultUsers)
	deps := app.DefaultDeps(fake)
	deps.Mount = fake.Routes
	h, err := app.NewHandler(&cfg, deps)
	if err != nil {
		return err
	}
	l, err := listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	log.Printf("Secret Santa DEV server (simulated Google sign-in) on %s", l.Addr())
	return app.Serve(ctx, l, h)
}
