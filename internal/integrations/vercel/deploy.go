package vercel

import (
	"context"
	"os/exec"
	"slices"

	"github.com/jmurrah/crake/internal/integrations"
)

func cliCommand(ctx context.Context, path string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, path, args...)
	command.Env = slices.DeleteFunc(command.Environ(), integrations.IsProviderEnvironment)
	command.Env = append(command.Env, ciEnabled, integrations.NoCurrentDirExecutableEnv)
	return command
}
