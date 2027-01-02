package connections

import (
	"context"
	"errors"
	"strings"

	"github.com/jmurrah/crake/internal/integrations"
	vercelapi "github.com/jmurrah/crake/internal/integrations/vercel"
)

// Check verifies read access to each declared target. Offline checks use local data only.
func Check(ctx context.Context, entries []NamedConnection, offline bool, getenv func(string) string) []Result {
	results := make([]Result, 0, len(entries))
	for _, entry := range entries {
		adapter, supported := verifiers[entry.Provider]
		problem := entry.Problem
		if problem == "" && supported {
			problem = adapter.validate(entry.Connection)
		}
		result := Result{NamedConnection: entry}
		switch {
		case problem != "":
			result.State, result.Detail = Invalid, problem
		case offline:
			result.State, result.Detail = Configured, "live access not checked"
		case !supported:
			result.State, result.Detail = Unsupported, "no read-only verifier for this provider"
		default:
			token := strings.TrimSpace(getenv(adapter.authEnv))
			if token == "" && entry.Provider == "supabase" {
				result.State, result.Detail = NeedsCredentials, "set "+adapter.authEnv
				break
			}
			state, detail, err := adapter.check(ctx, entry.Connection, token)
			if err == nil {
				result.State, result.Detail = state, detail
			} else if errors.Is(err, vercelapi.ErrSignInRequired) {
				result.State, result.Detail = NeedsCredentials, "sign in with the Vercel CLI or set "+adapter.authEnv
			} else if _, denied := errors.AsType[*integrations.AccessDenied](err); denied {
				result.State, result.Detail = NeedsAccess, err.Error()
			} else {
				result.State, result.Detail = Failed, err.Error()
			}
		}
		results = append(results, result)
	}
	return results
}
