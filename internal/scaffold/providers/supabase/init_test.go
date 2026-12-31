package supabase

import (
	"bytes"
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

	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
)

type managementTransport func(*http.Request) (*http.Response, error)

func (send managementTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return send(request)
}

func TestInitResumesAfterReadinessFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX initializer stand-in")
	}
	const (
		ref      = "abcdefghijklmnopqrst"
		token    = "private-management-token"
		password = "private-db-password"
		elevated = "sb_secret_example"
		keyID    = "c72143b4-67e8-4aca-9cd2-5409d11cba7b"
		key      = "sb_publishable_example"
	)
	root := t.TempDir()
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SUPABASE_ACCESS_TOKEN", token)
	t.Setenv("SUPABASE_DB_PASSWORD", password)
	t.Setenv("SUPABASE_ORG_SLUG", "test-org")
	t.Setenv("SUPABASE_REGION", "us-east-1")
	if err := os.WriteFile(filepath.Join(bin, "node"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "npm"), []byte("#!/bin/sh\nprintf '\"16.5.3\"\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	shim := "#!/bin/sh\n" +
		"test -z \"${SUPABASE_ACCESS_TOKEN+x}${SUPABASE_DB_PASSWORD+x}\" || exit 1\n" +
		"mkdir -p \"$3/src/app\"\n" +
		"printf '{}' > \"$3/package.json\"\n" +
		"printf 'starter' > \"$3/src/app/page.tsx\"\n"
	if err := os.WriteFile(filepath.Join(bin, "npx"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}

	project := "/v1/projects/" + ref
	var creations, migrations, healthChecks, fixtureReads int
	originalTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = originalTransport })
	http.DefaultTransport = managementTransport(func(request *http.Request) (*http.Response, error) {
		if request.Host == ref+".supabase.co" {
			if request.Method != "GET" || request.URL.RequestURI() != "/rest/v1/crake_smoke?select=message&id=eq.1" ||
				request.Header.Get("apikey") != key || request.Header.Get("Authorization") != "" {
				t.Fatal("incorrect Data API request or credential")
			}
			fixtureReads++
			rows := "[]"
			if fixtureReads > 1 {
				rows = `[{"message":"crake-ready"}]`
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(rows))}, nil
		}
		if request.Host != "api.supabase.com" || request.Header.Get("Authorization") != "Bearer "+token {
			t.Fatal("incorrect Management API host or authorization")
		}
		status, payload := 200, "{}"
		switch request.Method + " " + request.URL.RequestURI() {
		case "POST /v1/projects":
			creations++
			var body struct {
				Name     string
				Org      string                      `json:"organization_slug"`
				Password string                      `json:"db_pass"`
				Region   struct{ Type, Code string } `json:"region_selection"`
			}
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Name != "example" || body.Org != "test-org" || body.Password != password ||
				body.Region.Type != "specific" || body.Region.Code != "us-east-1" {
				t.Fatal("incorrect project creation parameters")
			}
			status, payload = 201, fmt.Sprintf(`{"ref":%q}`, ref)
		case "GET /v1/projects":
			payload = fmt.Sprintf(`[{"ref":%q,"name":"example","organization_slug":"test-org"}]`, ref)
		case "GET " + project + "/health?services=db,rest":
			healthChecks++
			if healthChecks == 1 {
				status, payload = 403, fmt.Sprintf(`{"message":%q}`, token)
			} else {
				payload = `[{"name":"db","status":"ACTIVE_HEALTHY","healthy":true},{"name":"rest","status":"ACTIVE_HEALTHY","healthy":true}]`
			}
		case "GET " + project + "/api-keys?reveal=false":
			payload = fmt.Sprintf(`[{"type":"secret","api_key":%q},{"type":"publishable","id":%q}]`, elevated, keyID)
		case "GET " + project + "/api-keys/" + keyID + "?reveal=true":
			payload = fmt.Sprintf(`{"type":"publishable","api_key":%q}`, key)
		case "GET " + project + "/database/migrations":
			payload = "[]"
			if migrations > 0 {
				payload = `[{"name":"crake_smoke_fixture","version":"20261230123456"}]`
			}
		case "POST " + project + "/database/migrations":
			migrations++
			if request.Header.Get("Idempotency-Key") != "crake_smoke_fixture" {
				t.Fatal("migration request is missing its stable idempotency key")
			}
			var body struct{ Name, Query string }
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Name != "crake_smoke_fixture" || !strings.Contains(body.Query, "'crake-ready'") {
				t.Fatal("starter migration did not include the fixture")
			}
			// Simulate a lost success response after the provider applied the migration.
			status = 500
		default:
			t.Fatalf("unexpected Management API request %s %s", request.Method, request.URL)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(payload))}, nil
	})

	var progressLog bytes.Buffer
	progress := func(message string) { progressLog.WriteString(message) }
	destination := filepath.Join(root, "example")
	readFile := func(name string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(destination, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	_, err := Init(context.Background(), root, "example", false, "", os.Getenv, progress, nextjs.InstallOutput{}, nil)
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") || !strings.Contains(err.Error(), "crake init example --resume") ||
		strings.Contains(err.Error(), token) {
		t.Fatalf("unexpected readiness result: %v", err)
	}
	if readFile(".crake-supabase-ref") != ref+"\n" {
		t.Fatal("project ref was not recorded before readiness failure")
	}

	if err := os.Remove(filepath.Join(destination, ".crake-supabase-ref")); err != nil {
		t.Fatal(err)
	}
	conflict := filepath.Join(destination, ".env.local")
	if err := os.WriteFile(conflict, []byte("developer settings"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SUPABASE_ORG_SLUG", "different-org")
	if _, err := Init(context.Background(), root, "example", true, ref, os.Getenv, progress, nextjs.InstallOutput{}, nil); err == nil ||
		!strings.Contains(err.Error(), "was not verified") {
		t.Fatalf("expected recovery to reject the wrong organization, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(destination, ".crake-supabase-ref")); !os.IsNotExist(err) {
		t.Fatalf("unverified project ref was recorded: %v", err)
	}

	t.Setenv("SUPABASE_ORG_SLUG", "test-org")
	if _, err := Init(context.Background(), root, "example", true, ref, os.Getenv, progress, nextjs.InstallOutput{}, nil); err == nil ||
		!strings.Contains(err.Error(), "existing file differs") {
		t.Fatalf("expected a local file conflict, got %v", err)
	}
	if creations != 1 || migrations != 0 || readFile(".env.local") != "developer settings" || readFile(".crake-supabase-ref") != ref+"\n" {
		t.Fatal("recovery changed hosted or existing local state beyond saving the verified ref")
	}
	if err := os.Remove(conflict); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"SUPABASE_DB_PASSWORD", "SUPABASE_ORG_SLUG", "SUPABASE_REGION"} {
		t.Setenv(name, "")
	}
	for _, want := range []string{"apply starter migration: HTTP 500", "did not return the expected smoke fixture"} {
		_, err := Init(context.Background(), root, "example", true, "", os.Getenv, progress, nextjs.InstallOutput{}, nil)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected %q, got %v", want, err)
		}
	}
	if _, err := Init(context.Background(), root, "example", true, "", os.Getenv, progress, nextjs.InstallOutput{}, nil); err != nil {
		t.Fatal(err)
	}
	if creations != 1 || migrations != 1 {
		t.Fatalf("got %d project creates and %d migration applies, want one each", creations, migrations)
	}
	wantEnv := "NEXT_PUBLIC_SUPABASE_URL=https://" + ref + ".supabase.co\nNEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY=" + key + "\n"
	if readFile(".env.local") != wantEnv {
		t.Fatal("incorrect app configuration")
	}
	route := readFile("src/app/api/smoke/route.ts")
	migration := readFile("supabase/migrations/20261230123456_crake_smoke_fixture.sql")
	if !strings.Contains(route, "/rest/v1/crake_smoke?") || !strings.Contains(migration, "for select to anon") {
		t.Fatal("missing Data API route or fixture read policy")
	}
	for _, secret := range []string{token, password, elevated} {
		if strings.Contains(progressLog.String(), secret) {
			t.Fatal("progress contains a credential")
		}
	}
}
