package connections

import (
	"context"
	"errors"
	"strings"

	"github.com/jmurrah/crake/internal/integrations"
	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	vercelapi "github.com/jmurrah/crake/internal/integrations/vercel"
)

type State string

const (
	Configured       State = "Configured"
	Verified         State = "Verified"
	NeedsCredentials State = "Needs credentials"
	NeedsAccess      State = "Access denied"
	Unsupported      State = "Unsupported"
	Failed           State = "Failed"
	Invalid          State = "Invalid"
	Attention        State = "Needs attention"
)

type Result struct {
	NamedConnection
	State  State
	Detail string
}

type verifier struct {
	authEnv  string
	validate func(Connection) string
	check    func(context.Context, Connection, string) (State, string, error)
}

var verifiers = map[string]verifier{
	"supabase": {
		authEnv: supabaseapi.AccessTokenEnv,
		validate: func(c Connection) string {
			if !supabaseapi.ValidRef(c.ProjectID) {
				return "invalid Supabase project ref"
			}
			return ""
		},
		check: func(ctx context.Context, c Connection, token string) (State, string, error) {
			status, err := supabaseapi.New(token).ProjectStatus(ctx, c.ProjectID, c.Account)
			if status == "ACTIVE_HEALTHY" {
				return Verified, "Supabase status " + status, err
			}
			return Attention, "Supabase status " + status, err
		},
	},
	"vercel": {
		authEnv: vercelapi.TokenEnv,
		validate: func(c Connection) string {
			if !(vercelapi.Target{Team: c.Account, Project: c.ProjectID}).Valid() {
				return "valid Vercel team and project IDs are required"
			}
			return ""
		},
		check: func(ctx context.Context, c Connection, token string) (State, string, error) {
			err := vercelapi.New(token).ProjectStatus(ctx, vercelapi.Target{Team: c.Account, Project: c.ProjectID})
			return Verified, "project read access confirmed", err
		},
	},
}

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
			authEnv := entry.AuthEnv
			if authEnv == "" {
				authEnv = adapter.authEnv
			}
			token := strings.TrimSpace(getenv(authEnv))
			if token == "" {
				result.State, result.Detail = NeedsCredentials, "set "+authEnv
				if entry.Provider == "vercel" && entry.AuthEnv == "" {
					session, err := vercelapi.OpenSession(ctx, "")
					if err == nil {
						err = session.VerifyProject(ctx, vercelapi.Target{Team: entry.Account, Project: entry.ProjectID})
					}
					if err == nil {
						result.State, result.Detail = Verified, "project read access confirmed with the Vercel CLI session"
					} else {
						result.Detail = "use a Vercel CLI session or set " + authEnv + ": " + err.Error()
					}
				}
				break
			}
			state, detail, err := adapter.check(ctx, entry.Connection, token)
			if err == nil {
				result.State, result.Detail = state, detail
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
