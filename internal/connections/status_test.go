package connections

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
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
		case "api.vercel.com/v9/projects/prj_Example":
			if r.URL.Query().Get("teamId") != "team_Example" {
				t.Fatal("Vercel request was not scoped to the team")
			}
			body = "{\"id\":\"prj_Example\",\"accountId\":\"team_Example\"}"
		case "api.supabase.com/v1/projects/bbbbbbbbbbbbbbbbbbbb":
			status, body = http.StatusForbidden, "{}"
		default:
			t.Fatalf("unexpected request to %s", r.URL)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	entries := []NamedConnection{
		{Name: "database", Connection: Connection{Provider: "supabase", ProjectID: "abcdefghijklmnopqrst", Account: "example-org"}},
		{Name: "hosting", Connection: Connection{Provider: "vercel", ProjectID: "prj_Example", Account: "team_Example"}},
		{Name: "wrong-org", Connection: Connection{Provider: "supabase", ProjectID: "abcdefghijklmnopqrst", Account: "wrong-org"}},
		{Name: "denied", Connection: Connection{Provider: "supabase", ProjectID: "bbbbbbbbbbbbbbbbbbbb"}},
		{Name: "missing", Connection: Connection{Provider: "supabase", ProjectID: "abcdefghijklmnopqrst", AuthEnv: "MISSING"}},
		{Name: "other", Connection: Connection{Provider: "aws", ProjectID: "example"}},
	}
	results := Check(context.Background(), entries, false, func(name string) string {
		if name == "MISSING" {
			return ""
		}
		return "test-token"
	})
	want := []State{Verified, Verified, Failed, NeedsAccess, NeedsCredentials, Unsupported}
	for i, result := range results {
		if result.State != want[i] || strings.Contains(result.Detail, "test-token") {
			t.Errorf("%s: got %+v", result.Name, result)
		}
	}
	if requests != 4 {
		t.Fatalf("got %d requests, want 4", requests)
	}
	results = Check(context.Background(), entries, true, func(string) string { t.Fatal("offline read credentials"); return "" })
	for _, result := range results {
		if result.State != Configured {
			t.Errorf("offline %s: %s", result.Name, result.State)
		}
	}
	if requests != 4 {
		t.Fatal("offline check made a request")
	}
}
