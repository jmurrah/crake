package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConnectionStatusReadsProjectDeclarations(t *testing.T) {
	root := t.TempDir()
	manifest := "version: 1\nconnections:\n  database:\n    provider: supabase\n    project_id: abcdefghijklmnopqrst\n  hosting:\n    provider: vercel\n    project_id: prj_Example\n    account: team_Example\n"
	if err := os.WriteFile(filepath.Join(root, "platform.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	exit := Run(context.Background(), []string{"connections", "--offline"}, root, nil, &stdout, &stderr)
	if exit != 0 || stderr.Len() != 0 || !strings.Contains(stdout.String(), "database") ||
		!strings.Contains(stdout.String(), "hosting") || !strings.Contains(stdout.String(), "live access not checked") {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, &stdout, &stderr)
	}

	if err := os.WriteFile(filepath.Join(root, "platform.yaml"), []byte("version: 1\nconnections: &bad {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	exit = Run(context.Background(), []string{"connections", "--offline"}, root, nil, &stdout, &stderr)
	if exit != exitFailure || !strings.Contains(stderr.String(), "anchors") {
		t.Fatalf("invalid manifest: exit %d, stderr %q", exit, &stderr)
	}
}

func TestConnectionStatusReadsExistingReceipts(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".crake-supabase-ref"), []byte("abcdefghijklmnopqrst\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".vercel"), 0o700); err != nil {
		t.Fatal(err)
	}
	receipt := "{\"Target\":{\"Team\":\"team_Example\",\"Project\":\"prj_Example\"},\"ID\":\"0123456789abcdef0123456789abcdef\",\"Database\":\"abcdefghijklmnopqrst\"}"
	if err := os.WriteFile(filepath.Join(root, ".vercel", "crake-preview.json"), []byte(receipt), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if exit := Run(context.Background(), []string{"connections", "--offline"}, root, nil, &stdout, &stderr); exit != 0 ||
		!strings.Contains(stdout.String(), "supabase") || !strings.Contains(stdout.String(), "prj_Example") {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, &stdout, &stderr)
	}
}

func TestNamedConnectionStatus(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "my-app")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := "version: 1\nconnections:\n  database:\n    provider: supabase\n    project_id: abcdefghijklmnopqrst\n  hosting:\n    provider: vercel\n    project_id: prj_Example\n    account: team_Example\n"
	if err := os.WriteFile(filepath.Join(project, "platform.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args            []string
		code            int
		present, absent string
	}{
		{[]string{"connections", "--unknown"}, exitUsage, "expected crake connections", ""},
		{[]string{"connections", "database", "--project", "my-app", "--offline"}, exitSuccess, "database", "hosting"},
		{[]string{"connections", "missing", "--project", "my-app"}, exitFailure, "not found", ""},
		{[]string{"supabase", "status"}, exitUsage, "unknown command", ""},
	} {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), tc.args, root, nil, &stdout, &stderr)
		output := stdout.String() + stderr.String()
		if code != tc.code || !strings.Contains(output, tc.present) || (tc.absent != "" && strings.Contains(output, tc.absent)) {
			t.Errorf("%v: exit %d, output %q", tc.args, code, output)
		}
	}
}
