package scaffold

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitRequiresNodeBeforeWriting(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	_, err := Create(context.Background(), root, "example", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "check Node.js") {
		t.Fatalf("createApp returned %v, want missing Node.js error", err)
	}
	if _, err := os.Stat(filepath.Join(root, "example")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("destination exists or could not be checked: %v", err)
	}
}

func TestCancelledInitLeavesNoDestination(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Create(ctx, root, "example", io.Discard)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("createApp returned %v, want context.Canceled", err)
	}
	if _, err := os.Stat(filepath.Join(root, "example")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("destination exists or could not be checked: %v", err)
	}
}

func TestInitFromCrakeCheckoutUsesTestApps(t *testing.T) {
	root := t.TempDir()
	module := []byte("module github.com/jmurrah/crake\n\ngo 1.23.0\n")
	if err := os.WriteFile(filepath.Join(root, "go.mod"), module, 0o644); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(root, ".test-apps", "sample-app")
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := Create(context.Background(), root, "sample-app", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "destination already exists: "+destination) {
		t.Fatalf("createApp returned %v, want collision at %s", err, destination)
	}
}
