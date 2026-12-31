package cli

import (
	"context"
	"fmt"
	"io"
	"slices"

	"github.com/jmurrah/crake/internal/cli/internal/command"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/toolchain"
)

func setupTools(ctx context.Context, args []string, stderr io.Writer) error {
	if len(args) < 2 || args[0] != subcommandSetup {
		return command.UsageError("select tools with crake tools setup <tool>...")
	}
	var debug io.Writer
	var tools []toolchain.Tool
	for _, name := range args[1:] {
		if name == flagDebug {
			debug = stderr
			continue
		}
		if slices.ContainsFunc(tools, func(tool toolchain.Tool) bool { return tool.Name == name }) {
			continue
		}
		tool, err := toolchain.Select(name)
		if err != nil {
			return command.UsageError(err.Error())
		}
		if _, err := tool.ExecutablePath(); err != nil {
			return err
		}
		tools = append(tools, tool)
	}
	if len(tools) == 0 {
		return command.UsageError("select at least one managed tool")
	}
	if _, err := toolchain.ExportDocs(); err != nil {
		return err
	}
	ui := terminal.New(stderr)
	for _, tool := range tools {
		label := tool.Name + " " + tool.Version
		ui.Step("Preparing " + label)
		if err := tool.Install(ctx, debug); err != nil {
			return fmt.Errorf("prepare %s: %w", label, err)
		}
		ui.Success(label + " ready")
	}
	return nil
}

func exportDocs(args []string, stdout io.Writer) error {
	if len(args) != 0 {
		return command.UsageError("crake docs takes no arguments")
	}
	directory, err := toolchain.ExportDocs()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, directory)
	return err
}
