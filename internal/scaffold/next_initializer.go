package scaffold

import (
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func runInitializer(ctx context.Context, npx, root, target string, output io.Writer) error {
	args := []string{"--yes", nextInitializerPackage, target, "--ts", "--app", "--use-npm", "--yes", "--disable-git"}
	shim := runtime.GOOS == "windows" && strings.EqualFold(filepath.Ext(npx), ".cmd")
	if shim {
		// The npm Windows shim needs cmd.exe. The project name is validated above.
		npx = "cmd.exe"
		args = append([]string{"/d", "/c", "npx.cmd"}, args...)
	}
	command := exec.CommandContext(ctx, npx, args...)
	command.Dir = root
	command.Stdout = output
	command.Stderr = output
	if shim {
		command.Env = append(command.Environ(), "NoDefaultCurrentDirectoryInExePath=1")
	}
	return command.Run()
}
