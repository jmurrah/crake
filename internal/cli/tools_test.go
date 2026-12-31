package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jmurrah/crake/internal/toolchain"
)

func TestDocsExportsReleaseReferencesWithoutTools(t *testing.T) {
	t.Setenv(toolchain.CacheEnv, t.TempDir())
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	var stdout, stderr bytes.Buffer
	exit := Run(t.Context(), []string{"docs"}, t.TempDir(), nil, &stdout, &stderr)
	if exit != exitSuccess || stderr.Len() != 0 {
		t.Fatalf("docs exited %d with %s", exit, &stderr)
	}
	bundle := strings.TrimSpace(stdout.String())
	for name, text := range map[string]string{
		"tools.json":               `"artifacts"`,
		"SHA256SUMS":               "supabase/cli-guidance.md",
		"supabase/cli-guidance.md": "# Supabase CLI",
		"vercel/deploy.txt":        "--project",
	} {
		data, err := os.ReadFile(filepath.Join(bundle, filepath.FromSlash(name)))
		if err != nil || !strings.Contains(string(data), text) {
			t.Errorf("missing %q in %s: %v", text, name, err)
		}
	}
}
