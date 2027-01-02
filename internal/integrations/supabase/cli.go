package supabase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jmurrah/crake/internal/integrations"
	"github.com/jmurrah/crake/internal/toolchain"
)

// BrowserSession runs native sign-in in a private temporary Supabase home.
// The CLI's file fallback transfers only the credential issued for this run.
func BrowserSession(ctx context.Context, input io.Reader, output io.Writer) (*Client, error) {
	path, err := findCLI(ctx)
	if err != nil {
		return nil, err
	}
	directory, err := os.MkdirTemp("", supabaseSessionPrefix)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(directory)

	login := supabaseCommand(ctx, path, supabaseLogin, loginAgentFlag, loginProfileFlag, loginProfile)
	login.Dir = directory
	login.Env = append(login.Env, supabaseHomeEnv+"="+directory, noKeyringAssignment, integrations.SupabaseTelemetryOff)
	if err := runInteractiveLogin(ctx, login, input, output); err != nil {
		return nil, err
	}
	credential := filepath.Join(directory, supabaseCredentialFile)
	value, err := os.ReadFile(credential)
	if err != nil || strings.TrimSpace(string(value)) == "" {
		return nil, errors.New("Supabase browser sign-in did not supply an access token")
	}
	if err := os.Remove(credential); err != nil {
		return nil, errors.New("could not remove the temporary Supabase credential")
	}
	return New(strings.TrimSpace(string(value))), nil
}

func runInteractiveLogin(ctx context.Context, login *exec.Cmd, input io.Reader, output io.Writer) error {
	login.Stdin, login.Stdout, login.Stderr = input, output, output
	if err := login.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Supabase CLI sign-in failed")
	}
	return nil
}

func findCLI(ctx context.Context) (string, error) {
	path, err := toolchain.Lookup(ctx, toolchain.Supabase)
	if err != nil {
		var missing *integrations.InstallRequired
		if errors.As(err, &missing) {
			missing.Note = "Or set " + AccessTokenEnv + " for the Management API."
		}
		return "", err
	}
	return path, nil
}

func supabaseCommand(ctx context.Context, path string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(name) {
		case supabaseHomeEnv, supabaseProfileEnv, integrations.SupabaseTelemetryEnv:
			return false
		default:
			return strings.HasPrefix(strings.ToUpper(name), integrations.SupabaseEnvPrefix)
		}
	})
	return cmd
}

// Account verifies the Management API credential and returns its account email.
func (c *Client) Account(ctx context.Context) (string, error) {
	if strings.HasPrefix(c.token, publishablePrefix) || strings.HasPrefix(c.token, secretPrefix) {
		return "", fmt.Errorf("Supabase project API keys cannot sign in. Use browser sign-in or a personal access token from %s", PersonalAccessTokensURL)
	}
	var profile accountProfile
	if status, err := c.request(ctx, "verify account", http.MethodGet, profilePath, nil, &profile); err != nil {
		switch status {
		case http.StatusUnauthorized:
			return "", fmt.Errorf("Supabase rejected the access token (401). Sign in again or check that the personal access token is valid: %s", PersonalAccessTokensURL)
		case http.StatusForbidden:
			return "", fmt.Errorf("Supabase denied account access (403). Check the personal access token permissions: %s", PersonalAccessTokensURL)
		default:
			return "", err
		}
	}
	if profile.Email == "" {
		return "", fmt.Errorf("Supabase profile is missing the account email")
	}
	return profile.Email, nil
}
