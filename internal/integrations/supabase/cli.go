package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jmurrah/crake/internal/integrations"
	"github.com/jmurrah/crake/internal/toolchain"
)

// ErrSignInRequired indicates that the native CLI needs a new session.
var ErrSignInRequired = errors.New("Supabase CLI sign-in required; run supabase login")

// SavedAccount verifies the native CLI session and returns its account email.
func SavedAccount(ctx context.Context) (string, error) {
	path, err := findCLI(ctx)
	if err != nil {
		return "", err
	}
	return supabaseWhoAmI(ctx, path)
}

// Login runs the provider's interactive sign-in with the caller's terminal.
func Login(ctx context.Context, input io.Reader, output io.Writer) error {
	path, err := findCLI(ctx)
	if err != nil {
		return err
	}
	return runInteractiveLogin(ctx, supabaseCommand(ctx, path, supabaseLogin, "--agent=no"), input, output)
}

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

	login := supabaseCommand(ctx, path, supabaseLogin, "--agent=no", "--profile", "supabase")
	login.Dir = directory
	login.Env = append(login.Env, "SUPABASE_HOME="+directory, "SUPABASE_NO_KEYRING=1", "SUPABASE_TELEMETRY_DISABLED=1")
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

func supabaseWhoAmI(ctx context.Context, path string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, supabaseAccountTimeout)
	defer cancel()
	out, err := supabaseCommand(ctx, path, supabaseWhoami, "--output-format", "json", "--agent=no").Output()
	var result struct {
		Email string
		Error struct{ Code string }
	}
	decodeErr := json.Unmarshal(out, &result)
	switch {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case result.Error.Code == supabaseMissingToken || result.Error.Code == supabaseInvalidToken:
		return "", ErrSignInRequired
	case err != nil || decodeErr != nil || result.Email == "":
		return "", errors.New("could not verify Supabase CLI sign-in; run supabase whoami for details or supabase login to renew the session")
	default:
		return result.Email, nil
	}
}

func supabaseCommand(ctx context.Context, path string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(name) {
		case "SUPABASE_HOME", "SUPABASE_PROFILE", "SUPABASE_TELEMETRY_DISABLED":
			return false
		default:
			return strings.HasPrefix(strings.ToUpper(name), "SUPABASE_")
		}
	})
	return cmd
}
