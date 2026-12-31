package preview

import (
	"context"
	"errors"
	"os"

	"github.com/jmurrah/crake/internal/connections"
	vercelapi "github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold/providers/vercel"
)

type deployFunc func(context.Context, string, string, *connections.NamedConnection, bool, func(string) string, func(string)) (string, error)

type host struct {
	deploy deployFunc
	legacy func(string, func(string) string) bool
}

var hosts = map[string]host{
	"vercel": {deploy: func(ctx context.Context, directory, app string, connection *connections.NamedConnection, resume bool, getenv func(string) string, progress func(string)) (string, error) {
		var target *vercel.PreviewTarget
		if connection != nil {
			target = &vercel.PreviewTarget{
				Target:         vercelapi.Target{Team: connection.Account, Project: connection.ProjectID},
				AuthEnv:        connection.AuthEnv,
				ConnectionName: connection.Name,
			}
		}
		return vercel.Preview(ctx, directory, app, target, resume, getenv, progress)
	}, legacy: func(directory string, getenv func(string) string) bool {
		// Existing apps can recover from their receipt or use the original environment settings.
		_, err := vercel.ReadTarget(directory)
		return !errors.Is(err, os.ErrNotExist) || getenv(vercelapi.TeamEnv) != "" || getenv(vercelapi.ProjectEnv) != ""
	}},
}
