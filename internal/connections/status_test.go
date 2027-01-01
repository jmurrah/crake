package connections

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jmurrah/crake/internal/toolchain"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCheckUsesScopedReadOnlyRequests(t *testing.T) {
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	requests := 0
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("unexpected request method or authentication")
		}
		status, body := http.StatusOK, ""
		switch r.URL.Host + r.URL.Path {
		case "api.supabase.com/v1/projects/abcdefghijklmnopqrst":
			body = "{\"ref\":\"abcdefghijklmnopqrst\",\"organization_slug\":\"example-org\",\"status\":\"ACTIVE_HEALTHY\"}"
		case "api.supabase.com/v1/projects/bbbbbbbbbbbbbbbbbbbb":
			status, body = http.StatusForbidden, "{}"
		default:
			t.Fatalf("unexpected request to %s", r.URL)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	entries := []NamedConnection{
		{Name: "database", Connection: Connection{Provider: "supabase", ProjectID: "abcdefghijklmnopqrst", Account: "example-org"}},
		{Name: "wrong-org", Connection: Connection{Provider: "supabase", ProjectID: "abcdefghijklmnopqrst", Account: "wrong-org"}},
		{Name: "denied", Connection: Connection{Provider: "supabase", ProjectID: "bbbbbbbbbbbbbbbbbbbb"}},
		{Name: "other", Connection: Connection{Provider: "aws", ProjectID: "example"}},
	}
	results := Check(context.Background(), entries, false, func(name string) string {
		return "test-token"
	})
	want := []State{Verified, Failed, NeedsAccess, Unsupported}
	for i, result := range results {
		if result.State != want[i] || strings.Contains(result.Detail, "test-token") {
			t.Errorf("%s: got %+v", result.Name, result)
		}
	}
	if requests != 3 {
		t.Fatalf("got %d requests, want 3", requests)
	}
	results = Check(context.Background(), entries, true, func(string) string { t.Fatal("offline read credentials"); return "" })
	for _, result := range results {
		if result.State != Configured {
			t.Errorf("offline %s: %s", result.Name, result.State)
		}
	}
	if requests != 3 {
		t.Fatal("offline check made a request")
	}
}

func TestVercelStatusUsesPinnedCLISession(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider stand-in uses POSIX shell")
	}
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
	script := `#!/bin/sh
test "$1" = api && test "$2" = '/v9/projects/prj_Example?teamId=team_Example' || exit 1
case "$VERCEL_TOKEN" in
  test-token|'') echo '{"id":"prj_Example","accountId":"team_Example"}';;
  *) echo '{"error":{"code":"forbidden"}}'; exit 1;;
esac
`
	if err := os.WriteFile(executable, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	entries := []NamedConnection{{Name: "hosting", Connection: Connection{Provider: "vercel", ProjectID: "prj_Example", Account: "team_Example"}}}
	for _, tc := range []struct {
		token    string
		expected State
	}{{"test-token", Verified}, {"", Verified}, {"denied-token", NeedsAccess}} {
		result := Check(t.Context(), entries, false, func(string) string { return tc.token })[0]
		if result.State != tc.expected {
			t.Fatalf("expected %s, got %s: %s", tc.expected, result.State, result.Detail)
		}
	}
}
func TestMissingSupabaseCredential(t *testing.T) {
	result := Check(t.Context(), []NamedConnection{{Name: "database", Connection: Connection{Provider: "supabase", ProjectID: "abcdefghijklmnopqrst", Account: "example-org"}}}, false, func(string) string { return "" })[0]
	if result.State != NeedsCredentials {
		t.Fatalf("expected missing credential, got %+v", result)
	}
}
