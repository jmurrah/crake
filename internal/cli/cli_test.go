package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpScreens(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, tc := range []struct {
		args  []string
		usage string
	}{
		{nil, "crake <command> [options]"},
		{[]string{"init", "--help"}, "crake init [<name>]"},
		{[]string{"help", "connections"}, "crake connections"},
		{[]string{"tools", "--help"}, "crake tools setup"},
	} {
		var stdout, stderr bytes.Buffer
		exit := Run(context.Background(), tc.args, t.TempDir(), nil, &stdout, &stderr)
		if exit != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), tc.usage) ||
			!strings.Contains(stdout.String(), "https://github.com/jmurrah/crake/blob/main/README.md#") {
			t.Errorf("args %v: exit %d, stdout %q, stderr %q", tc.args, exit, &stdout, &stderr)
		}
	}
}

func TestInitRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		args []string
		code int
	}{
		{[]string{"init"}, 2},
		{[]string{"init", "--unknown"}, 2},
		{[]string{"init", "example"}, 2},
		{[]string{"init", "example", "extra"}, 2},
		{[]string{"init", "../outside"}, 1},
		{[]string{"init", "com1"}, 1},
		{[]string{"init", "with space"}, 1},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			root := t.TempDir()
			var stdout, stderr bytes.Buffer
			exit := Run(context.Background(), tt.args, root, nil, &stdout, &stderr)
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
	t.Setenv("CRAKE_PLAIN_PROMPTS", "1")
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
			input, err := os.CreateTemp(t.TempDir(), "answers")
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			if _, err := input.WriteString("\n"); err != nil {
				t.Fatal(err)
			}
			if _, err := input.Seek(0, 0); err != nil {
				t.Fatal(err)
			}
			exit := Run(context.Background(), []string{"init", "existing"}, root, input, &stdout, &stderr)
			if exit == 0 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "already exists") {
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

func TestInitDetectsPendingSetupBeforeScaffolding(t *testing.T) {
	t.Setenv("CRAKE_PLAIN_PROMPTS", "1")
	root := t.TempDir()
	record := filepath.Join(root, ".existing.crake-init.json")
	data := []byte(`{"ID":"0123456789abcdef0123456789abcdef","Name":"existing","Team":"team_Example","HostingProject":"prj_Example"}`)
	if err := os.WriteFile(record, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "existing"), 0755); err != nil {
		t.Fatal(err)
	}
	input, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	if _, err := input.WriteString("existing\n3\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := input.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	code := Run(t.Context(), []string{"init"}, root, input, &out, &diag)
	if code == 0 || !strings.Contains(diag.String(), "prj_Example") || strings.Contains(diag.String(), "Tech stack") {
		t.Fatalf("unexpected recovery flow: %s", diag.String())
	}
	if after, err := os.ReadFile(record); err != nil || !bytes.Equal(data, after) {
		t.Fatal("cancellation changed pending setup")
	}
}
