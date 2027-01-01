package initapp

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func TestResourceLinks(t *testing.T) {
	var out bytes.Buffer
	w := wizard{output: &out, ui: terminal.New(&out)}
	state := &initproject.State{
		Plan:        initproject.Plan{Name: "my-app", TeamSlug: "my-team"},
		DatabaseRef: "abcdefghijklmnopqrst", HostingProject: "prj_Example",
		DeploymentURL: "https://my-app.vercel.app",
	}
	w.resourceLinks(context.Background(), state, initproject.Setup{}, false)
	for _, link := range []string{
		"https://supabase.com/dashboard/project/abcdefghijklmnopqrst",
		"https://vercel.com/my-team/my-app",
		"https://my-app.vercel.app",
	} {
		if !strings.Contains(out.String(), link) {
			t.Errorf("missing %s in %q", link, out.String())
		}
	}
	if strings.Contains(out.String(), "configured") || !strings.HasPrefix(out.String(), "\n") {
		t.Fatalf("unexpected resource output %q", out.String())
	}
}
