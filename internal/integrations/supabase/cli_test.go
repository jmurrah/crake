package supabase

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

func TestBrowserSessionUsesFreshProviderCredential(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX Supabase CLI stand-in")
	}
	t.Setenv(toolchain.CacheEnv, t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("SUPABASE_HOME", t.TempDir())
	t.Setenv("SUPABASE_PROFILE", "ignored-profile")
	t.Setenv(AccessTokenEnv, "ignored-token")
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
	const freshToken = "sbp_oauth_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	shim := `#!/bin/sh
set -eu
test "$*" = 'login --agent=no --profile supabase'
test "$SUPABASE_NO_KEYRING" = 1
test -z "${SUPABASE_ACCESS_TOKEN+x}"
test "$PWD" = "$SUPABASE_HOME" || test "$PWD" = "/private$SUPABASE_HOME"
umask 077
printf '%s\n' '` + freshToken + `' > "$SUPABASE_HOME/access-token"
`
	if err := os.WriteFile(executable, []byte(shim), 0700); err != nil {
		t.Fatal(err)
	}
	client, err := BrowserSession(context.Background(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	client.http.Transport = testTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/v1/profile" || r.Header.Get("Authorization") != "Bearer "+freshToken {
			t.Fatal("account request did not use the new browser credential")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"primary_email":"fixture@example.test"}`)),
		}, nil
	})
	email, err := client.Account(context.Background())
	if err != nil || email != "fixture@example.test" {
		t.Fatalf("Account returned %q, %v", email, err)
	}
	entries, err := os.ReadDir(os.TempDir())
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporary credential directory was left behind: %v, %v", entries, err)
	}
}

func TestAccountExplainsWrongCredential(t *testing.T) {
	for _, token := range []string{"sb_publishable_example", "sb_secret_example"} {
		client := New(token)
		client.url = "http://127.0.0.1:0"
		_, err := client.Account(context.Background())
		if err == nil || !strings.Contains(err.Error(), PersonalAccessTokensURL) || strings.Contains(err.Error(), token) {
			t.Fatal("expected a credential type error without the credential value")
		}
	}
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
