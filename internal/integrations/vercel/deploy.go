package vercel

import (
	"context"
	"os/exec"
	"slices"
	"strings"
)

func cliCommand(ctx context.Context, path string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, path, args...)
	command.Env = slices.DeleteFunc(command.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		name = strings.ToUpper(name)
		return strings.HasPrefix(name, "SUPABASE_") || strings.HasPrefix(name, "VERCEL_")
	})
	command.Env = append(command.Env, "CI=1", "NoDefaultCurrentDirectoryInExePath=1")
	return command
}
