package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewUsesSelectedHostingConnection(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "example")
	if err := os.Mkdir(app, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := `version: 1
connections:
  hosting:
    provider: vercel
    project_id: prj_Example
    account: team_Example
    auth_env: FIXTURE_HOST_TOKEN
  cloud:
    provider: gcp
    project_id: example
`
	if err := os.WriteFile(filepath.Join(app, "platform.yaml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, ".crake-supabase-ref"), []byte("abcdefghijklmnopqrst\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FIXTURE_HOST_TOKEN", "")
	for _, tc := range []struct {
		name string
		want string
	}{
		{"hosting", "set FIXTURE_HOST_TOKEN"},
		{"cloud", "does not support previews"},
	} {
		var stdout, stderr bytes.Buffer
		exit := Run(context.Background(), []string{"preview", "example", "--connection", tc.name}, root, nil, &stdout, &stderr)
		if exit != exitFailure || stdout.Len() != 0 || !strings.Contains(stderr.String(), tc.want) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", tc.name, exit, &stdout, &stderr)
		}
	}
}
