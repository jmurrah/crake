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
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/jmurrah/crake/internal/connections"
	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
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
	migrated := false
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
		case "GET /v1/projects/abcdefghijklmnopqrst/database/migrations":
			if migrated {
				return 200, `[{"name":"crake_smoke_fixture","version":"20260829120000"}]`
			}
			return 200, "[]"
		case "POST /v1/projects/abcdefghijklmnopqrst/database/migrations":
			migrated = true
			return 201, "{}"
		case "GET /rest/v1/crake_smoke":
			if r.Header.Get("apikey") != "sb_publishable_fixture" {
				t.Error("fixture request used the wrong application key")
			}
			return 200, `[{"message":"crake-ready"}]`
		case "GET /api/smoke":
			return 200, `{"message":"crake-ready"}`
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
	state, err := New(root, Plan{Name: "new-app", Organization: "fixture", Region: "us-east-1", Team: "team_Fixture"})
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

func TestGuidedInitCanLeaveConfigurationOrDeploymentForLater(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider CLI stand-in uses a POSIX shell")
	}
	for _, tc := range []struct {
		name      string
		hosting   SetupMode
		wantHosts int
	}{
		{name: "create both projects only", hosting: CreateOnly, wantHosts: 0},
		{name: "configure hosting without deploying", hosting: ConfigureNow, wantHosts: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			root := t.TempDir()
			installStubs(t, root)
			t.Setenv("CRAKE_FIXTURE_DIR", root)

			var generatedPassword string
			mockProvider(t, func(r *http.Request) (int, string) {
				switch r.Method + " " + r.URL.Path {
				case "GET /v1/organizations/fixture/projects":
					return 200, `{"projects":[],"pagination":{"offset":0,"count":0}}`
				case "POST /v1/projects":
					var body struct {
						Password string `json:"db_pass"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Password) < 24 {
						t.Fatal("Supabase did not receive a generated password")
					}
					generatedPassword = body.Password
					return 201, `{"ref":"abcdefghijklmnopqrst"}`
				case "GET /v1/projects/abcdefghijklmnopqrst":
					return 200, `{"ref":"abcdefghijklmnopqrst","organization_slug":"fixture","status":"COMING_UP"}`
				default:
					t.Fatalf("create-only attempted to configure the Supabase project: %s %s", r.Method, r.URL.Path)
					return 500, "{}"
				}
			})
			session, err := vercel.OpenSession(ctx, "")
			if err != nil {
				t.Fatal(err)
			}
			state, err := New(root, Plan{
				Name: "new-app", Organization: "fixture", Region: "us-east-1", Team: "team_Fixture",
				DatabaseSetup: CreateOnly, HostingSetup: tc.hosting,
			})
			if err != nil {
				t.Fatal(err)
			}
			// Resume the saved plan to exercise the same choices after interruption.
			state, err = Load(root, "new-app")
			if err != nil {
				t.Fatal(err)
			}
			setup := Setup{Root: root, Database: supabaseapi.New("token"), Hosting: session, Progress: func(string) {}}
			if err := state.Run(ctx, setup); err != nil {
				t.Fatal(err)
			}
			history, err := os.ReadFile(filepath.Join(root, "calls"))
			if err != nil || string(history) != "create\n" {
				t.Fatalf("expected only Vercel create, got %q, read error %v", history, err)
			}
			body, err := os.ReadFile(filepath.Join(root, "project-body"))
			if err != nil || strings.Contains(string(body), "environmentVariables") {
				t.Fatalf("the Vercel project received unexpected app settings, read error %v", err)
			}
			manifest, err := os.ReadFile(filepath.Join(state.Destination(), "platform.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if generatedPassword == "" || strings.Contains(string(manifest), generatedPassword) {
				t.Fatal("generated password leaked into platform.yaml or was absent from the provider request")
			}
			var inventory struct {
				Resources map[string]connections.Connection
			}
			if err := yaml.Unmarshal(manifest, &inventory); err != nil {
				t.Fatal(err)
			}
			if inventory.Resources["database"].ProjectID != "abcdefghijklmnopqrst" {
				t.Fatal("Supabase project ref is missing from manual setup inventory")
			}
			if tc.hosting == CreateOnly && inventory.Resources["hosting"].ProjectID != "prj_Fixture" {
				t.Fatal("Vercel project ID is missing from manual setup inventory")
			}
			bindings, err := connections.Read(state.Destination())
			if err != nil || len(bindings) != tc.wantHosts || (tc.wantHosts == 1 && bindings[0].ProjectID != "prj_Fixture") {
				t.Fatalf("unexpected active bindings %+v, error %v", bindings, err)
			}
			for _, name := range []string{".env.local", ".crake-supabase-ref", "app/api/smoke/route.ts"} {
				if _, err := os.Lstat(filepath.Join(state.Destination(), name)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("manual database setup left %s, stat error %v", name, err)
				}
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
	state, err := New(root, Plan{Name: "new-app", Organization: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	setup := Setup{Database: supabaseapi.New("fixture"), Progress: func(string) {}}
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
	state, err := New(root, Plan{Name: "new-app", Organization: "fixture", Team: "team_Fixture"})
	if err != nil {
		t.Fatal(err)
	}
	state.DatabaseRef, state.HostingProject = "abcdefghijklmnopqrst", "prj_Fixture"
	if err := os.Mkdir(state.Destination(), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state.Destination(), ownerFile), []byte(state.ID+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := state.Cleanup(ctx, Setup{Database: supabaseapi.New("fixture"), Hosting: session, Progress: func(string) {}}); err != nil {
		t.Fatal(err)
	}
	history, err := os.ReadFile(filepath.Join(root, "calls"))
	if err != nil || string(history) != "delete\n" || deleted != 1 {
		t.Fatalf("expected one deletion per provider, got Supabase %d and Vercel %q, read error %v", deleted, history, err)
	}
	for _, path := range []string{state.Destination(), state.receipt} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("cleanup left %s: %v", path, err)
		}
	}
}

func TestCleanupPreservesUnownedLocalFiles(t *testing.T) {
	root := t.TempDir()
	state, err := New(root, Plan{Name: "new-app"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(state.Destination(), 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(state.Destination(), "keep.txt")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := state.Cleanup(context.Background(), Setup{Progress: func(string) {}}); err == nil {
		t.Fatal("cleanup accepted an unowned directory")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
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
case "$*" in
  "deploy --help") echo --project; exit 0;;
  "api --help") echo --confirm-name; exit 0;;
esac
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
