package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jmurrah/crake/internal/toolchain"
)

func TestInitReportsSavedLoginBeforeWriting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX Supabase CLI stand-in")
	}
	root := t.TempDir()
	global := t.TempDir()
	t.Setenv("PATH", global)
	if err := os.WriteFile(filepath.Join(global, "supabase"), []byte("#!/bin/sh\nexit 99\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(toolchain.CacheEnv, t.TempDir())
	tool, err := toolchain.Select(toolchain.Supabase)
	if err != nil {
		t.Fatal(err)
	}
	executable, err := tool.ExecutablePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(executable), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SUPABASE_ACCESS_TOKEN", "")
	t.Setenv("SUPABASE_DB_PASSWORD", "fixture-db-secret")
	t.Setenv("SUPABASE_KEY", "fixture-elevated-key")
	shim := `#!/bin/sh
test "$*" = 'whoami --output-format json --agent=no' || exit 1
test -z "${SUPABASE_DB_PASSWORD+x}${SUPABASE_KEY+x}${SUPABASE_ACCESS_TOKEN+x}" || exit 1
printf '{"email":"fixture@example.test"}\n'
`
	if err := os.WriteFile(executable, []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	for _, args := range [][]string{{"init", "--check"}, {"init", "example"}} {
		stdout.Reset()
		stderr.Reset()
		exit := Run(context.Background(), args, root, nil, &stdout, &stderr)
		if exit != exitFailure || !strings.Contains(stdout.String()+stderr.String(), "Supabase CLI signed in") ||
			!strings.Contains(stderr.String(), "SUPABASE_ACCESS_TOKEN") {
			t.Fatalf("expected saved account and missing provisioning credential: %d, %s, %s", exit, &stdout, &stderr)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("preflight changed the project directory: %v, %v", entries, err)
	}
}
