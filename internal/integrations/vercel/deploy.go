package vercel

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"

	"github.com/jmurrah/crake/internal/toolchain"
)

func FindCLI(ctx context.Context) (string, error) {
	path, err := toolchain.Lookup(ctx, toolchain.Vercel)
	if err != nil {
		return "", err
	}
	probe, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	command := cliCommand(probe, path, "deploy", "--help")
	out, err := command.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--project") {
		if probe.Err() != nil {
			return "", probe.Err()
		}
		return "", errors.New("managed Vercel CLI does not support deploy --project")
	}
	return path, nil
}

func Deploy(ctx context.Context, path, directory, token string, target Target, attempt, ref, supabaseURL, supabaseKey string) error {
	ctx, cancel := context.WithTimeout(ctx, submitTimeout)
	defer cancel()

	const urlKey = "NEXT_PUBLIC_SUPABASE_URL"
	const publishableKey = "NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY"
	urlValue := urlKey + "=" + supabaseURL
	keyValue := publishableKey + "=" + supabaseKey
	args := []string{"deploy", "--yes", "--scope", target.Team, "--project", target.Project, "--target", previewTarget, "--no-wait",
		"--meta", attemptMeta + "=" + attempt, "--meta", databaseMeta + "=" + ref,
		"--env", urlValue, "--build-env", urlValue, "--env", keyValue, "--build-env", keyValue}
	command := cliCommand(ctx, path, args...)
	command.Dir = directory
	command.Env = append(command.Env, TokenEnv+"="+token, TeamEnv+"="+target.Team, ProjectEnv+"="+target.Project)
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("Vercel CLI deployment did not confirm submission; inspect the recorded attempt before retrying")
	}
	return nil
}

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
