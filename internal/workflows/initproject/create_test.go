package initproject

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/jmurrah/crake/internal/connections"
	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	"github.com/jmurrah/crake/internal/toolchain"
)

type providerTransport func(*http.Request) (*http.Response, error)

func (f providerTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRetryReusesBothProjectsAndDeploysAgainAfterBuildFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider CLI stand-in uses a POSIX shell")
	}
	ctx := context.Background()
	root := t.TempDir()
	installStubs(t, root)
	t.Setenv("CRAKE_FIXTURE_DIR", root)

	creates := 0
	mockProvider(t, func(r *http.Request) (int, string) {
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/organizations/fixture/projects":
			return 200, `{"projects":[],"pagination":{"offset":0,"count":0}}`
		case "POST /v1/projects":
			creates++
			var body struct {
				Organization string `json:"organization_slug"`
				Password     string `json:"db_pass"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Organization != "fixture" || body.Password != "private-password" {
				t.Error("create was not authorized for the selected organization and password")
			}
			return 201, `{"ref":"abcdefghijklmnopqrst"}`
		case "GET /v1/projects/abcdefghijklmnopqrst":
			return 200, `{"ref":"abcdefghijklmnopqrst","organization_slug":"fixture","status":"ACTIVE_HEALTHY"}`
		case "GET /v1/projects/abcdefghijklmnopqrst/health":
			return 200, `[{"name":"db","status":"ACTIVE_HEALTHY","healthy":true},{"name":"rest","status":"ACTIVE_HEALTHY","healthy":true}]`
		case "GET /v1/projects/abcdefghijklmnopqrst/api-keys":
			return 200, `[{"type":"publishable","api_key":"sb_publishable_fixture"}]`
		default:
			t.Fatalf("unexpected provider request to %s %s", r.Method, r.URL)
			return 500, "{}"
		}
	})
	session, err := vercel.OpenSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	setup := Setup{Root: root, Database: supabaseapi.New("private-pat"), DatabasePassword: "private-password", Hosting: session, Progress: func(string) {}}
	var stages []Stage
	setup.Stage = func(stage Stage, work func() error) error {
		stages = append(stages, stage)
		return work()
	}
	state, err := New(root, Plan{Name: "new-app", Next: nextjs.DefaultConfig(), Organization: "fixture", Region: "us-east-1", Team: "team_Fixture", DeployNow: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.Run(ctx, setup); err == nil || !strings.Contains(err.Error(), "ERROR") {
		t.Fatalf("expected a terminal deployment failure, got %v", err)
	}
	state, err = Load(root, "new-app")
	if err != nil {
		t.Fatal(err)
	}
	if err := state.Run(ctx, setup); err != nil {
		t.Fatal(err)
	}
	wantStages := []Stage{AppStage, DatabaseStage, DatabaseConfigStage, HostingStage, DeploymentStage}
	wantStages = append(wantStages, wantStages[2:]...)
	if !slices.Equal(stages, wantStages) {
		t.Fatalf("stages = %v, want %v", stages, wantStages)
	}
	if creates != 1 || state.DeploymentURL != "https://fixture.vercel.app" {
		t.Fatalf("created %d Supabase projects, production URL %q", creates, state.DeploymentURL)
	}
	history, err := os.ReadFile(filepath.Join(root, "calls"))
	if err != nil || string(history) != "create\ndeploy\ndeploy\n" {
		t.Fatalf("unexpected Vercel writes %q, read error %v", history, err)
	}
	body, err := os.ReadFile(filepath.Join(root, "project-body"))
	if err != nil || !strings.Contains(string(body), "sb_publishable_fixture") || strings.Contains(string(body), "private-") {
		t.Fatalf("expected only the publishable key in Vercel settings, read error %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(state.Destination(), "lib/supabase/browser.ts")); err != nil || !strings.Contains(string(data), "@supabase/supabase-js") {
		t.Fatalf("missing client: %v", err)
	}
	manifest, err := os.ReadFile(filepath.Join(state.Destination(), "platform.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"private-pat", "private-password", "sb_publishable_fixture", "auth_env"} {
		if strings.Contains(string(manifest), value) {
			t.Fatalf("generated manifest contains credential or runtime settings")
		}
	}
	bindings, err := connections.Read(state.Destination())
	if err != nil || len(bindings) != 2 || bindings[0].ProjectID != "abcdefghijklmnopqrst" || bindings[1].ProjectID != "prj_Fixture" {
		t.Fatalf("unexpected saved bindings %+v, error %v", bindings, err)
	}
}

func TestGuidedInitCanSkipProvidersOrDeferDeployment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider CLI stand-in uses POSIX shell")
	}
	for _, team := range []string{"", "team_Fixture"} {
		t.Run(team+"-manual", func(t *testing.T) {
			root := t.TempDir()
			installStubs(t, root)
			t.Setenv("CRAKE_FIXTURE_DIR", root)
			mockProvider(t, func(r *http.Request) (int, string) { t.Fatalf("unexpected request to %s", r.URL); return 500, "{}" })
			plan := Plan{Name: "new-app", Next: nextjs.DefaultConfig(), Team: team}
			setup := Setup{Root: root, Progress: func(string) {}}
			if team != "" {
				session, err := vercel.OpenSession(t.Context(), "")
				if err != nil {
					t.Fatal(err)
				}
				setup.Hosting = session
			}
			state, err := New(root, plan)
			if err != nil {
				t.Fatal(err)
			}
			if err := state.Run(t.Context(), setup); err != nil {
				t.Fatal(err)
			}
			entries, err := connections.Read(state.Destination())
			if err != nil {
				t.Fatal(err)
			}
			history, err := os.ReadFile(filepath.Join(root, "calls"))
			if team == "" {
				if state.Started() {
					t.Fatal("local setup created a recovery identity")
				}
				if _, err := os.Stat(state.receipt); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("unexpected local setup record")
				}
				if len(entries) != 0 || !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("no provider should be created: %v, %s, %v", entries, history, err)
				}
			} else if len(entries) != 1 || entries[0].ProjectID != "prj_Fixture" || string(history) != "create\n" || err != nil {
				t.Fatalf("expected configured hosting without deployment: %v, %s, %v", entries, history, err)
			}
		})
	}
}

func TestUnconfirmedCreateIsCheckedBeforeAnotherWrite(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	creates, inventory := 0, 0
	mockProvider(t, func(r *http.Request) (int, string) {
		switch r.Method {
		case http.MethodGet:
			inventory++
			if inventory == 1 {
				return 200, `{"projects":[],"pagination":{"offset":0,"count":0}}`
			}
			return 200, `{"projects":[{"name":"new-app"}],"pagination":{"offset":0,"count":1}}`
		case http.MethodPost:
			creates++
			return 504, "{}"
		default:
			t.Fatalf("unexpected request %s", r.Method)
			return 500, "{}"
		}
	})
	state, err := New(root, Plan{Name: "new-app", Next: nextjs.DefaultConfig(), Organization: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	setup := Setup{Database: supabaseapi.New("fixture"), Progress: func(string) {}}
	state.ID = newAttemptID()
	if err := state.setupDatabase(ctx, setup); err == nil {
		t.Fatal("expected an unconfirmed response")
	}
	state, err = Load(root, state.Name)
	if err != nil {
		t.Fatal(err)
	}
	var uncertain *UnresolvedCreate
	if err := state.setupDatabase(ctx, setup); !errors.As(err, &uncertain) || !uncertain.Exists {
		t.Fatalf("expected unresolved ownership after finding the project, got %v", err)
	}
	if creates != 1 || inventory != 2 || len(state.Resources()) != 0 {
		t.Fatalf("expected one write and no deletion claim, got %d creates and %v", creates, state.Resources())
	}
}

func TestCleanupDeletesOnlyRecordedResources(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider CLI stand-in uses a POSIX shell")
	}
	ctx := context.Background()
	root := t.TempDir()
	installStubs(t, root)
	t.Setenv("CRAKE_FIXTURE_DIR", root)
	deleted := 0
	mockProvider(t, func(r *http.Request) (int, string) {
		if r.URL.Path != "/v1/projects/abcdefghijklmnopqrst" {
			t.Fatalf("unexpected cleanup target %s", r.URL.Path)
		}
		switch r.Method {
		case http.MethodGet:
			return 200, `{"ref":"abcdefghijklmnopqrst","organization_slug":"fixture"}`
		case http.MethodDelete:
			deleted++
			return 200, "{}"
		default:
			t.Fatalf("unexpected cleanup method %s", r.Method)
			return 500, "{}"
		}
	})
	session, err := vercel.OpenSession(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	state, err := New(root, Plan{Name: "new-app", Next: nextjs.DefaultConfig(), Organization: "fixture", Team: "team_Fixture"})
	if err != nil {
		t.Fatal(err)
	}
	state.ID = newAttemptID()
	state.DatabaseRef, state.HostingProject = "abcdefghijklmnopqrst", "prj_Fixture"
	if err := state.save(); err != nil {
		t.Fatal(err)
	}
	state, err = Load(root, state.Name)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.Cleanup(ctx, Setup{Hosting: session, Progress: func(string) {}}); err == nil || !strings.Contains(err.Error(), "Supabase session") {
		t.Fatalf("expected missing Supabase session to block cleanup: %v", err)
	}
	if state.CleanupStarted || deleted != 0 {
		t.Fatal("cleanup started without required session")
	}
	if _, err := os.Stat(filepath.Join(root, "calls")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("Vercel was contacted for deletion before checking sessions")
	}
	if err := os.Mkdir(state.Destination(), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state.Destination(), ownerFile), []byte(state.ID+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(state.Destination(), "user.ts")
	if err := os.WriteFile(local, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := state.Cleanup(ctx, Setup{Database: supabaseapi.New("fixture"), Hosting: session, Progress: func(string) {}}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(local); err != nil || string(data) != "keep" {
		t.Fatal("cleanup changed local code")
	}
	history, err := os.ReadFile(filepath.Join(root, "calls"))
	if err != nil || string(history) != "delete\n" || deleted != 1 {
		t.Fatalf("expected one deletion per provider, got Supabase %d and Vercel %q, read error %v", deleted, history, err)
	}
	for _, path := range []string{filepath.Join(state.Destination(), ownerFile), state.receipt} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("cleanup left %s: %v", path, err)
		}
	}
}

func mockProvider(t *testing.T, response func(*http.Request) (int, string)) {
	t.Helper()
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	http.DefaultTransport = providerTransport(func(r *http.Request) (*http.Response, error) {
		code, body := response(r)
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
}

func installStubs(t *testing.T, root string) {
	t.Helper()
	dir := filepath.Join(root, "bin")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(toolchain.CacheEnv, filepath.Join(root, "tool-cache"))
	stubs := map[string]string{
		"node": "exit 0",
		"npm":  `printf '"16.0.0"\n'`,
		"npx":  `printf '{}\n' > "$3/package.json"`,
		"vercel": `
case "$1:$2" in
  api:/v10/projects\?search=*)
    echo '{"projects":[],"pagination":{"next":null}}';;
  api:/v10/projects\?ids=prj_Fixture)
    echo '[{"id":"prj_Fixture","accountId":"team_Fixture"}]';;
  api:/v2/deployments/dpl_Fixture/aliases\?teamId=team_Fixture)
    echo '{"aliases":[{"alias":"fixture-long.vercel.app"},{"alias":"fixture.vercel.app"}]}';;
  api:/v11/projects\?teamId=team_Fixture)
    cat > "$CRAKE_FIXTURE_DIR/project-body"
    echo create >> "$CRAKE_FIXTURE_DIR/calls"
    echo '{"id":"prj_Fixture","name":"new-app","accountId":"team_Fixture"}';;
  api:/v9/projects/prj_Fixture\?teamId=team_Fixture)
    case "$*" in
      *"-X DELETE --confirm-name /v9/projects/prj_Fixture") echo delete >> "$CRAKE_FIXTURE_DIR/calls";;
      *) echo '{"id":"prj_Fixture","accountId":"team_Fixture"}';;
    esac;;
  api:/v7/deployments\?limit=100\&projectId=prj_Fixture)
    if [ ! -f "$CRAKE_FIXTURE_DIR/attempt" ]; then echo '{"deployments":[],"pagination":{"next":null}}'; exit 0; fi
    attempt="$(sed -n 's/.*--meta crakeAttempt=\([a-f0-9]*\).*/\1/p' "$CRAKE_FIXTURE_DIR/attempt")"
    [ -n "$attempt" ] || exit 1
    state=ERROR
    [ "$(grep -c deploy "$CRAKE_FIXTURE_DIR/calls")" = 2 ] && state=READY
    printf '{"deployments":[{"uid":"dpl_Fixture","url":"fixture.vercel.app","projectId":"prj_Fixture","target":"production","readyState":"%s","meta":{"crakeAttempt":"%s"}}],"pagination":{"next":null}}\n' "$state" "$attempt";;
  deploy:--yes)
    echo deploy >> "$CRAKE_FIXTURE_DIR/calls"
    printf '%s\n' "$*" > "$CRAKE_FIXTURE_DIR/attempt";;
  *) exit 1;;
esac
`,
	}
	for name, body := range stubs {
		path := filepath.Join(dir, name)
		if name == toolchain.Vercel {
			tool, err := toolchain.Select(name)
			if err != nil {
				t.Fatal(err)
			}
			path, err = tool.ExecutablePath()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(path, []byte(fmt.Sprintf("#!/bin/sh\n%s\n", body)), 0755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUnresolvedDeploymentRequiresReconciliation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider stand-in uses POSIX shell")
	}
	root := t.TempDir()
	installStubs(t, root)
	t.Setenv("CRAKE_FIXTURE_DIR", root)
	session, err := vercel.OpenSession(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	state, err := New(root, Plan{Name: "new-app", Team: "team_Fixture", Next: nextjs.DefaultConfig(), DeployNow: true})
	if err != nil {
		t.Fatal(err)
	}
	state.ID = newAttemptID()
	state.HostingProject, state.DeploymentAttempt = "prj_Fixture", newAttemptID()
	if err := state.save(); err != nil {
		t.Fatal(err)
	}
	var unresolved *vercel.UnresolvedDeployment
	if err := state.deployHosting(t.Context(), Setup{Hosting: session}); !errors.As(err, &unresolved) {
		t.Fatalf("expected reconciliation, got %v", err)
	}
	if state.DeploymentAttempt != unresolved.Attempt {
		t.Fatal("lost recorded attempt")
	}
	if err := os.WriteFile(filepath.Join(root, "attempt"), []byte("--meta crakeAttempt="+state.DeploymentAttempt), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "calls"), []byte("deploy\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := state.AuthorizeDeploymentRetry(t.Context(), session, unresolved); err == nil {
		t.Fatal("retry authorized despite matching attempt")
	}
	if err := os.Remove(filepath.Join(root, "attempt")); err != nil {
		t.Fatal(err)
	}
	if err := state.AuthorizeDeploymentRetry(t.Context(), session, unresolved); err != nil {
		t.Fatal(err)
	}
	recovered, err := Load(root, state.Name)
	if err != nil || recovered.DeploymentAttempt != "" {
		t.Fatalf("expected cleared attempt: %v %v", recovered, err)
	}
}

func TestInvalidRecordCannotAuthorizeRecovery(t *testing.T) {
	root := t.TempDir()
	_, record, err := Paths(root, "new-app")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(record, []byte(`{"Name":"new-app","HostingProject":"prj_Example"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root, "new-app"); err == nil {
		t.Fatal("accepted unscoped project")
	}
}

func TestFinishAfterFailedDeployment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider stand-in uses POSIX shell")
	}
	root := t.TempDir()
	installStubs(t, root)
	t.Setenv("CRAKE_FIXTURE_DIR", root)
	session, err := vercel.OpenSession(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	state, err := New(root, Plan{Name: "new-app", Next: nextjs.DefaultConfig(), Team: "team_Fixture", DeployNow: true})
	if err != nil {
		t.Fatal(err)
	}
	setup := Setup{Root: root, Hosting: session}
	if err := state.Run(t.Context(), setup); !errors.Is(err, ErrDeployment) {
		t.Fatalf("expected deployment failure: %v", err)
	}
	if err := state.DeferDeployment(); err != nil {
		t.Fatal(err)
	}
	state, err = Load(root, state.Name)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.Run(t.Context(), setup); err != nil {
		t.Fatal(err)
	}
	history, err := os.ReadFile(filepath.Join(root, "calls"))
	if err != nil || string(history) != "create\ndeploy\n" {
		t.Fatalf("unexpected writes %q: %v", history, err)
	}
	entries, err := connections.Read(state.Destination())
	if err != nil || len(entries) != 1 || entries[0].ProjectID != "prj_Fixture" {
		t.Fatalf("missing hosting connection: %v %v", entries, err)
	}
}
