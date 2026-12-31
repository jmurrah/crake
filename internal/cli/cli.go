package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/jmurrah/crake/internal/cli/commands/connection"
	"github.com/jmurrah/crake/internal/cli/commands/initapp"
	"github.com/jmurrah/crake/internal/cli/commands/preview"
	"github.com/jmurrah/crake/internal/cli/internal/command"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/integrations"
)

// Run executes a Crake command and returns its process exit code.
func Run(ctx context.Context, args []string, root string, terminal *os.File, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == commandHelp || isHelp(args[0]))) {
		printHelp(stdout, "")
		return exitSuccess
	}
	if len(args) > 1 && args[0] == commandHelp {
		args = append(append([]string(nil), args[1:]...), flagHelpLong)
	}
	if len(args) == 2 && isHelp(args[1]) {
		switch args[0] {
		case commandInit, commandPreview, commandConnections, commandTools, commandDocs:
			printHelp(stdout, args[0])
			return exitSuccess
		}
	}
	if len(args) == 2 && args[0] == commandConnections && isHelp(args[1]) {
		printHelp(stdout, commandConnections)
		return exitSuccess
	}

	var err error
	switch args[0] {
	case commandTools:
		err = setupTools(ctx, args[1:], stderr)
	case commandDocs:
		err = exportDocs(args[1:], stdout)
	case commandInit:
		err = initapp.Run(ctx, args[1:], root, terminal, stdout, stderr)
	case commandPreview:
		err = preview.Run(ctx, args[1:], root, stdout, stderr)
	case commandConnections:
		err = connection.Run(ctx, args[1:], root, stdout)
	default:
		err = command.UsageError(fmt.Sprintf("unknown command %q", args[0]))
	}
	return reportResult(stderr, err, args[0])
}

func isHelp(arg string) bool {
	return arg == flagHelpShort || arg == flagHelpLong
}

func reportResult(stderr io.Writer, err error, commandName string) int {
	if err == nil {
		return exitSuccess
	}
	var install *integrations.InstallRequired
	if errors.As(err, &install) {
		printInstallHelp(stderr, install)
		return exitFailure
	}
	var invalid command.UsageError
	if errors.As(err, &invalid) {
		ui := terminal.New(stderr)
		ui.Error(invalid.Error())
		ui.Blank()
		printHelp(stderr, commandName)
		return exitUsage
	}
	terminal.New(stderr).Error(err.Error())
	return exitFailure
}
