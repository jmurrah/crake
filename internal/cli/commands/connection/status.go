package connection

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jmurrah/crake/internal/cli/internal/command"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/connections"
	"github.com/jmurrah/crake/internal/scaffold"
)

const (
	projectFlag   = "--project"
	offlineFlag   = "--offline"
	statusTimeout = time.Minute
)

func Run(ctx context.Context, args []string, root string, output io.Writer) error {
	const usage = "expected crake connections [<connection>] [--project <name>] [--offline]"
	offline := false
	var name, project string
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == projectFlag && project == "" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && args[i+1] != "":
			i++
			project = args[i]
		case arg == offlineFlag && !offline:
			offline = true
		case strings.HasPrefix(arg, "-") || name != "" || arg == "":
			return command.UsageError(usage)
		default:
			name = arg
		}
	}
	directory := root
	if project != "" {
		var err error
		directory, _, err = scaffold.Destination(root, project)
		if err != nil {
			return err
		}
	}
	directory, err := filepath.Abs(directory)
	if err != nil {
		return err
	}
	entries, err := connections.Read(directory)
	if err != nil {
		return err
	}
	if name != "" {
		index := slices.IndexFunc(entries, func(entry connections.NamedConnection) bool { return entry.Name == name })
		if index < 0 {
			return fmt.Errorf("connection %q not found in %s", name, directory)
		}
		entries = entries[index : index+1]
	}
	ui := terminal.New(output)
	ui.Section("Connections")
	ui.Row("Project", directory)
	if len(entries) == 0 {
		ui.Blank()
		ui.Line("  No connections found in platform.yaml or local Crake receipts.")
		return nil
	}
	ui.Blank()
	ui.Line(fmt.Sprintf("    %-18s %-12s %-18s %s", "NAME", "PROVIDER", "STATUS", "TARGET"))
	if !offline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, statusTimeout)
		defer cancel()
	}
	ok := true
	for _, result := range connections.Check(ctx, entries, offline, os.Getenv) {
		provider, target := result.Provider, result.ProjectID
		if result.State == connections.Invalid {
			provider, target = "invalid", ""
		}
		line := fmt.Sprintf("%-18s %-12s %-18s %s", result.Name, provider, result.State, target)
		switch result.State {
		case connections.Verified:
			ui.Success(line)
		case connections.Configured:
			ui.Step(line)
		default:
			ui.Failure(line)
			ok = false
		}
		ui.Line("      " + result.Detail)
	}
	if !ok {
		return fmt.Errorf("one or more connections need attention")
	}
	return nil
}
