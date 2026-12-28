package scaffold

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Create initializes an app and returns its absolute destination.
func Create(ctx context.Context, root, name string, output io.Writer) (string, error) {
	if len(name) > maxProjectNameLength || !projectName.MatchString(name) || windowsDeviceName.MatchString(name) {
		return "", fmt.Errorf("invalid project name %q: use a portable npm name with lowercase letters, digits, and single hyphens", name)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	target := filepath.Join(appParent(root), name)
	destination, err := filepath.Abs(filepath.Join(root, target))
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(destination); err == nil {
		return "", fmt.Errorf("destination already exists: %s", destination)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if _, err := exec.LookPath(nodeExecutable); err != nil {
		return "", fmt.Errorf("check Node.js: make node available on PATH: %w", err)
	}
	npx, err := exec.LookPath(npxExecutable)
	if err != nil {
		return "", err
	}

	if target != name {
		if err := os.MkdirAll(filepath.Dir(destination), scaffoldDirMode); err != nil {
			return "", err
		}
	}

	// Reserve the name before the initializer can populate the directory.
	if err := os.Mkdir(destination, scaffoldDirMode); err != nil {
		return "", err
	}
	if err := runInitializer(ctx, npx, root, target, output); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if cleanupErr := os.Remove(destination); cleanupErr != nil && !errors.Is(cleanupErr, fs.ErrNotExist) {
			return "", fmt.Errorf("run create-next-app (files remain at %s): %w", destination, err)
		}
		return "", fmt.Errorf("run create-next-app: %w", err)
	}

	return destination, nil
}

func appParent(root string) string {
	module, err := os.ReadFile(filepath.Join(root, goModuleFile))
	if err != nil {
		return "."
	}
	fields := strings.Fields(string(module))
	if len(fields) >= 2 && fields[0] == "module" && fields[1] == crakeModulePath {
		return LocalTestAppsDir
	}
	return "."
}
