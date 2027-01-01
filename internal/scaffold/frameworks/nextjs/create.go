package nextjs

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jmurrah/crake/internal/scaffold"
)

//go:embed templates/AGENTS.md
var agentsInstructions string

// Create runs the official initializer.
func Create(ctx context.Context, root, name string, config Config, install InstallOutput) (string, error) {
	if err := config.Validate(); err != nil {
		return "", err
	}
	destination, target, err := scaffold.Destination(root, name)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, err := os.Lstat(destination); err == nil {
		return "", fmt.Errorf("destination already exists: %s", destination)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if _, err := exec.LookPath(nodeExecutable); err != nil {
		return "", fmt.Errorf("check Node.js: make node available on PATH. %s: %w", nodeInstallHelp, err)
	}
	npx, err := exec.LookPath(npxExecutable)
	if err != nil {
		return "", fmt.Errorf("check npx: %s: %w", nodeInstallHelp, err)
	}

	npm, err := exec.LookPath(npmExecutable)
	if err != nil {
		return "", fmt.Errorf("check npm: %s: %w", nodeInstallHelp, err)
	}
	if _, err := exec.LookPath(config.PackageManager); err != nil {
		return "", fmt.Errorf("check %s: choose npm or install %s (%s): %w", config.PackageManager, config.PackageManager, config.managerGuide(), err)
	}

	var version string
	if err := install.stage(ctx, "Resolving create-next-app version", func(ctx context.Context) (string, error) {
		var err error
		version, err = resolveInitializer(ctx, npm, root, install.Log)
		return "", err
	}); err != nil {
		return "", install.diagnose(err)
	}

	if target != name {
		if err := os.MkdirAll(filepath.Dir(destination), appDirMode); err != nil {
			return "", err
		}
	}

	// Reserve the name before the initializer can populate the directory.
	if err := os.Mkdir(destination, appDirMode); err != nil {
		return "", err
	}
	if err := install.stage(ctx, "Installing with create-next-app "+version, func(ctx context.Context) (string, error) {
		if err := runInitializer(ctx, npx, root, target, version, config, install.Log); err != nil {
			return "", err
		}
		if err := scaffold.WriteStarterFile(destination, "AGENTS.md", agentsInstructions); err != nil {
			return "", fmt.Errorf("write app AGENTS.md: %w", err)
		}
		return installedVersion(destination, version), nil
	}); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return "", fmt.Errorf("run create-next-app at %s (inspect any files left there): %w", destination, install.diagnose(err))
	}
	return destination, nil
}
