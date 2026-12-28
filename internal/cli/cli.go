package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/jmurrah/crake/internal/scaffold"
)

// Run executes a Crake command and returns its process exit code.
func Run(ctx context.Context, args []string, root string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == commandHelp || args[0] == flagHelpShort || args[0] == flagHelpLong {
		fmt.Fprint(stdout, usage)
		return exitSuccess
	}

	if args[0] != commandInit {
		return usageError(stderr, "unknown command %q", args[0])
	}

	if len(args) == 2 && (args[1] == flagHelpShort || args[1] == flagHelpLong) {
		fmt.Fprint(stdout, usage)
		return exitSuccess
	}
	if len(args) != 2 || args[1] == "" {
		return usageError(stderr, "init requires exactly one project name")
	}
	name := args[1]
	if strings.HasPrefix(name, "-") {
		return usageError(stderr, "unknown option %q", name)
	}

	destination, err := scaffold.Create(ctx, root, name, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "crake: %v\n", err)
		return exitFailure
	}

	fmt.Fprintln(stdout, destination)
	return exitSuccess
}

func usageError(stderr io.Writer, format string, args ...any) int {
	fmt.Fprintf(stderr, "crake: "+format+"\n\n", args...)
	fmt.Fprint(stderr, usage)
	return exitUsage
}
