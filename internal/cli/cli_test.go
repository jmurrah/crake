package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if exit := Run(context.Background(), []string{"init", "--help"}, t.TempDir(), &stdout, &stderr); exit != 0 {
		t.Fatalf("help exited %d: %s", exit, &stderr)
	}
	if !strings.Contains(stdout.String(), "Usage: crake init") || stderr.Len() != 0 {
		t.Errorf("got stdout %q, stderr %q", &stdout, &stderr)
	}
}

func TestInitRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		args []string
		code int
	}{
		{[]string{"init"}, 2},
		{[]string{"init", "--unknown"}, 2},
		{[]string{"init", "example", "extra"}, 2},
		{[]string{"init", "../outside"}, 1},
		{[]string{"init", "com1"}, 1},
		{[]string{"init", "with space"}, 1},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			root := t.TempDir()
			var stdout, stderr bytes.Buffer
			exit := Run(context.Background(), tt.args, root, &stdout, &stderr)
			if exit != tt.code || stdout.Len() != 0 || stderr.Len() == 0 {
				t.Fatalf("got exit %d, stdout %q, stderr %q", exit, &stdout, &stderr)
			}
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 {
				t.Fatalf("expected no files, got %v, %v", entries, err)
			}
		})
	}
}

func TestInitPreservesExistingDestination(t *testing.T) {
	for _, kind := range []string{"file", "directory"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			destination := filepath.Join(root, "existing")
			original := destination
			if kind == "directory" {
				if err := os.Mkdir(destination, 0o755); err != nil {
					t.Fatal(err)
				}
				original = filepath.Join(destination, "keep.txt")
			}
			if err := os.WriteFile(original, []byte("keep me"), 0o644); err != nil {
				t.Fatal(err)
			}

			var stdout, stderr bytes.Buffer
			exit := Run(context.Background(), []string{"init", "existing"}, root, &stdout, &stderr)
			if exit == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "destination already exists") {
				t.Fatalf("collision returned exit %d, stdout %q, stderr %q", exit, &stdout, &stderr)
			}
			content, err := os.ReadFile(original)
			if err != nil || string(content) != "keep me" {
				t.Fatalf("original content changed: %q, %v", content, err)
			}
			if kind == "directory" {
				entries, err := os.ReadDir(destination)
				if err != nil || len(entries) != 1 {
					t.Fatalf("destination contents changed: %v, %v", entries, err)
				}
			}
		})
	}
}
