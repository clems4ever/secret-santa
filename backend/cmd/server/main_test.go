package main

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

var good = map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "s", "ADDR": "127.0.0.1:0"}

func TestRunServesUntilCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run(ctx, nil, env(good), net.Listen); err != nil {
		t.Fatal(err)
	}
}

func TestRunErrors(t *testing.T) {
	ctx := context.Background()
	if err := run(ctx, nil, env(map[string]string{"SESSION_SECRET": "x", "GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "s"}), net.Listen); err == nil {
		t.Error("bad config should fail")
	}
	bad := map[string]string{"DATA_FILE": t.TempDir(), "GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "s"}
	if err := run(ctx, nil, env(bad), net.Listen); err == nil {
		t.Error("unreadable data file should fail")
	}
	failListen := func(string, string) (net.Listener, error) { return nil, errors.New("port taken") }
	if err := run(ctx, nil, env(good), failListen); err == nil || !strings.Contains(err.Error(), "port taken") {
		t.Errorf("listen error = %v", err)
	}
}

func TestRunRequiresGoogleCredentials(t *testing.T) {
	if err := run(context.Background(), nil, env(nil), net.Listen); err == nil {
		t.Fatal("missing credentials should fail")
	}
}

func TestRunRejectsBadFlags(t *testing.T) {
	ctx := context.Background()
	if err := run(ctx, []string{"--default-language", "de"}, env(good), net.Listen); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("err = %v", err)
	}
	if err := run(ctx, []string{"--nope"}, env(good), net.Listen); err == nil {
		t.Fatal("unknown flag should fail")
	}
}
