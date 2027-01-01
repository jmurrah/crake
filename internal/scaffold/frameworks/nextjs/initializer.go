package nextjs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// InstallOutput controls how the caller presents the installer and its output.
type InstallOutput struct {
	Log io.Writer
	Run func(ctx context.Context, label string, work func(context.Context) (string, error)) error
}

func (o InstallOutput) stage(ctx context.Context, label string, work func(context.Context) (string, error)) error {
	if o.Run == nil {
		_, err := work(ctx)
		return err
	}
	return o.Run(ctx, label, work)
}

func (o InstallOutput) diagnose(err error) error {
	if o.Log != nil || errors.Is(err, context.Canceled) {
		return err
	}
	return fmt.Errorf("%w. Use --debug to see installer output", err)
}

func resolveInitializer(ctx context.Context, npm, root string, log io.Writer) (string, error) {
	command := initializerCommand(ctx, npm, root, "view", nextInitializerPackage+"@latest", "version", "--json")
	command.Stderr = log
	output, err := command.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("resolve create-next-app version: %w", err)
	}
	var version string
	if err := json.Unmarshal(output, &version); err != nil || !packageVersion.MatchString(version) {
		return "", errors.New("npm returned an invalid create-next-app version")
	}
	return version, nil
}

func runInitializer(ctx context.Context, npx, root, target, version string, config Config, log io.Writer) error {
	args := append([]string{"--yes", nextInitializerPackage + "@" + version, target}, config.arguments()...)
	command := initializerCommand(ctx, npx, root, args...)
	command.Stdout, command.Stderr = log, log
	return command.Run()
}

// InstallPackages adds dependencies using the app's selected package manager.
func InstallPackages(ctx context.Context, destination string, config Config, install InstallOutput, packages ...string) error {
	if err := config.Validate(); err != nil {
		return err
	}
	manager, err := exec.LookPath(config.PackageManager)
	if err != nil {
		return fmt.Errorf("check %s: %w", config.PackageManager, err)
	}
	verb := "add"
	if config.PackageManager == NPM {
		verb = "install"
	}
	err = install.stage(ctx, "Installing Supabase SDK with "+config.PackageManager, func(ctx context.Context) (string, error) {
		command := initializerCommand(ctx, manager, destination, append([]string{verb}, packages...)...)
		command.Stdout, command.Stderr = install.Log, install.Log
		return "Supabase SDK installed", command.Run()
	})
	if err != nil {
		return install.diagnose(err)
	}
	return nil
}

func installedVersion(destination, initializerVersion string) string {
	data, err := os.ReadFile(filepath.Join(destination, nextPackageManifest))
	if err == nil {
		var manifest struct{ Version string }
		if json.Unmarshal(data, &manifest) == nil && packageVersion.MatchString(manifest.Version) {
			return "Installed Next.js " + manifest.Version
		}
	}
	return "Installed with create-next-app " + initializerVersion
}

func initializerCommand(ctx context.Context, executable, root string, args ...string) *exec.Cmd {
	shim := runtime.GOOS == "windows" && strings.EqualFold(filepath.Ext(executable), ".cmd")
	if shim {
		// npm shims require cmd.exe. Executable names, versions, and app names are validated.
		args = append([]string{"/d", "/c", filepath.Base(executable)}, args...)
		executable = "cmd.exe"
	}
	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = root
	command.Env = slices.DeleteFunc(command.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		name = strings.ToUpper(name)
		return strings.HasPrefix(name, "SUPABASE_") || strings.HasPrefix(name, "VERCEL_")
	})
	if shim {
		command.Env = append(command.Env, "NoDefaultCurrentDirectoryInExePath=1")
	}
	return command
}
