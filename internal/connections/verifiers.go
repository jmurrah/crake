package connections

import (
	"context"

	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	vercelapi "github.com/jmurrah/crake/internal/integrations/vercel"
)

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
			if status == supabaseapi.ActiveHealthy {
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
			session, err := vercelapi.OpenSession(ctx, token)
			if err == nil {
				err = session.VerifyProject(ctx, vercelapi.Target{Team: c.Account, Project: c.ProjectID})
			}
			return Verified, "project read access confirmed", err
		},
	},
}
