package nextjs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jmurrah/crake/internal/scaffold"
)

// Create initializes an app and returns its absolute destination. The optional check runs before writes.
func Create(ctx context.Context, root, name string, install InstallOutput, check func() error) (string, error) {
	return create(ctx, root, name, install, check, nil)
}

// CreateTracked records a reserved directory if the initializer leaves partial files.
func CreateTracked(ctx context.Context, root, name string, install InstallOutput, recordPartial func(string) error) (string, error) {
	return create(ctx, root, name, install, nil, recordPartial)
}

func create(ctx context.Context, root, name string, install InstallOutput, check func() error, recordPartial func(string) error) (string, error) {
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
	if check != nil {
		if err := check(); err != nil {
			return "", err
		}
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
		if err := runInitializer(ctx, npx, root, target, version, install.Log); err != nil {
			return "", err
		}
		return installedVersion(destination, version), nil
	}); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if cleanupErr := os.Remove(destination); cleanupErr != nil && !errors.Is(cleanupErr, fs.ErrNotExist) {
			if recordPartial != nil {
				err = errors.Join(err, recordPartial(destination))
			}
			return "", fmt.Errorf("run create-next-app (files remain at %s): %w", destination, install.diagnose(err))
		}
		return "", fmt.Errorf("run create-next-app: %w", install.diagnose(err))
	}

	return destination, nil
}

// AppRouterDir returns the generated App Router directory relative to the app root.
func AppRouterDir(destination string) (string, error) {
	nested := filepath.Join(sourceDir, appDir)
	if _, err := os.Stat(filepath.Join(destination, nested)); err == nil {
		return nested, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return appDir, nil
}
