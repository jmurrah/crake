package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jmurrah/crake/internal/integrations"
	"github.com/jmurrah/crake/internal/toolchain"
)

func TestMissingSupabaseInstallHelp(t *testing.T) {
	t.Setenv(toolchain.CacheEnv, t.TempDir())
	t.Setenv("SUPABASE_ACCESS_TOKEN", "")
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("TERM", "xterm-256color")

	for _, tc := range []struct {
		name    string
		noColor string
		colored bool
	}{
		{"color", "", true},
		{"no color", "1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tc.noColor)
			var stderr bytes.Buffer
			printInstallHelp(&stderr, &integrations.InstallRequired{Title: "Download a Crake release", Instructions: "Download a Crake release", Action: "Source build only", Commands: []string{toolchain.SetupCommand + " supabase"}, Docs: toolchain.SetupDocs, Note: "SUPABASE_ACCESS_TOKEN"})
			output := stderr.String()
			for _, want := range []string{"Download a Crake release", "Source build only", "crake tools setup supabase", "#managed-tools-and-offline-docs", "SUPABASE_ACCESS_TOKEN"} {
				if !strings.Contains(output, want) {
					t.Errorf("missing %q in %q", want, output)
				}
			}
			if strings.Contains(output, "\x1b[") != tc.colored {
				t.Errorf("unexpected color in %q", output)
			}
		})
	}
}
