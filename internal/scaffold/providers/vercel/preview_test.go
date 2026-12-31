package vercel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jmurrah/crake/internal/toolchain"
)

type managementTransport func(*http.Request) (*http.Response, error)

func (send managementTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return send(request)
}

func TestPreviewResumesAfterUnconfirmedSubmission(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX Vercel CLI stand-in")
	}
	const (
		ref        = "abcdefghijklmnopqrst"
		token      = "private-vercel-token"
		bypass     = "private-preview-protection-secret"
		deployID   = "dpl_abc123"
		previewURL = "https://example-preview.vercel.app"
	)
	root := t.TempDir()
	t.Setenv(toolchain.CacheEnv, t.TempDir())
	tool, err := toolchain.Select(toolchain.Vercel)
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
	app := filepath.Join(root, "example")
	if err := os.Mkdir(app, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, contents := range map[string]string{
		filepath.Join(app, ".crake-supabase-ref"): ref + "\n",
		filepath.Join(app, "package.json"):        "{}\n",
		filepath.Join(app, ".env.local"): "NEXT_PUBLIC_SUPABASE_URL=https://" + ref +
			".supabase.co\nNEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY=sb_publishable_example\n",
		executable: `#!/bin/sh
if [ "$2" = "--help" ]; then
  printf '%s\n' '--project <id>'
  exit 0
fi
test -z "${SUPABASE_ACCESS_TOKEN+x}${VERCEL_AUTOMATION_BYPASS_SECRET+x}" || exit 2
test -n "$VERCEL_TOKEN" && test "$VERCEL_ORG_ID" = team_test && test "$VERCEL_PROJECT_ID" = prj_test || exit 2
printf '%s\n' "$@" >> submitted
exit 1
`,
	} {
		if err := os.WriteFile(path, []byte(contents), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SUPABASE_ACCESS_TOKEN", "private-supabase-token")
	t.Setenv("VERCEL_TOKEN", token)
	t.Setenv("VERCEL_ORG_ID", "team_test")
	t.Setenv("VERCEL_PROJECT_ID", "prj_test")
	t.Setenv("VERCEL_AUTOMATION_BYPASS_SECRET", bypass)

	var baseline bool
	var deploymentTarget = "production"
	var smokeChecks int
	originalTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	http.DefaultTransport = managementTransport(func(request *http.Request) (*http.Response, error) {
		var payload string
		switch request.URL.Host {
		case "api.vercel.com":
			query := request.URL.Query()
			if request.URL.Path != "/v7/deployments" || request.Header.Get("Authorization") != "Bearer "+token ||
				query.Get("teamId") != "team_test" || query.Get("projectId") != "prj_test" {
				t.Fatalf("unexpected Vercel lookup: %s", request.URL)
			}
			if query.Get("target") == "production" {
				payload = `{"deployments":[]}`
				if baseline {
					payload = `{"deployments":[{"projectId":"prj_test","target":"production","readyState":"READY"}]}`
				}
			} else {
				data, err := os.ReadFile(filepath.Join(app, ".vercel", "crake-preview.json"))
				if err != nil {
					t.Fatal(err)
				}
				var receipt struct{ ID string }
				if err := json.Unmarshal(data, &receipt); err != nil || query.Get("meta-crakeAttempt") != receipt.ID {
					t.Fatalf("lookup did not reuse the saved attempt: %v", err)
				}
				payload = fmt.Sprintf(`{"deployments":[{"uid":%q,"projectId":"prj_test","target":%q,"readyState":"READY","url":"example-preview.vercel.app","meta":{"crakeAttempt":%q,"crakeSupabaseRef":%q}}],"pagination":{"next":null}}`,
					deployID, deploymentTarget, receipt.ID, ref)
			}
		case "example-preview.vercel.app":
			if request.URL.Path != "/api/smoke" || request.Header.Get("Authorization") != "" ||
				request.Header.Get("x-vercel-protection-bypass") != bypass {
				t.Fatalf("incorrect smoke request: %s", request.URL)
			}
			smokeChecks++
			payload = `{"message":"crake-ready"}`
		default:
			t.Fatalf("unexpected request: %s", request.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})

	if _, err := Preview(context.Background(), app, "example", nil, false, os.Getenv, nil); err == nil ||
		!strings.Contains(err.Error(), "needs a ready Production baseline") {
		t.Fatalf("expected missing baseline to block deployment, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(app, "submitted")); !os.IsNotExist(err) {
		t.Fatalf("CLI ran without a Production baseline: %v", err)
	}
	baseline = true
	if _, err := Preview(context.Background(), app, "example", nil, false, os.Getenv, nil); err == nil ||
		!strings.Contains(err.Error(), "did not confirm submission") {
		t.Fatalf("expected an unconfirmed submission, got %v", err)
	}
	if _, err := Preview(context.Background(), app, "example", nil, false, os.Getenv, nil); err == nil ||
		!strings.Contains(err.Error(), "attempt already exists") {
		t.Fatalf("expected existing attempt to block a second upload, got %v", err)
	}
	t.Setenv("VERCEL_ORG_ID", "")
	t.Setenv("VERCEL_PROJECT_ID", "")
	if _, err := Preview(context.Background(), app, "example", nil, true, os.Getenv, nil); err == nil ||
		!strings.Contains(err.Error(), "does not match the recorded Preview attempt") || smokeChecks != 0 {
		t.Fatalf("unexpected result for a Production deployment: %v", err)
	}
	deploymentTarget = ""
	for range 2 {
		got, err := Preview(context.Background(), app, "example", nil, true, os.Getenv, nil)
		if err != nil || got != previewURL {
			t.Fatalf("resume returned %q, %v", got, err)
		}
	}
	id, err := os.ReadFile(filepath.Join(app, ".vercel", "crake-deployment-id"))
	if err != nil || strings.TrimSpace(string(id)) != deployID || smokeChecks != 2 {
		t.Fatalf("unexpected saved deployment or smoke count: %q, %v, %d", id, err, smokeChecks)
	}
	submissions, err := os.ReadFile(filepath.Join(app, "submitted"))
	if err != nil || strings.Count(string(submissions), "deploy\n") != 1 ||
		!strings.Contains(string(submissions), "--target\npreview\n") ||
		!strings.Contains(string(submissions), "NEXT_PUBLIC_SUPABASE_URL=https://"+ref+".supabase.co") {
		t.Fatalf("unexpected CLI submissions: %s, %v", submissions, err)
	}
}
