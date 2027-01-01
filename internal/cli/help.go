package cli

import (
	"io"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
)

func printHelp(out io.Writer, command string) {
	ui := terminal.New(out)
	ui.Section("Crake")
	ui.Line("Create and connect applications.")
	ui.Blank()
	ui.Section("Usage")
	switch command {
	case commandTools:
		ui.Line("  crake tools setup <supabase|vercel>... [--debug]")
		ui.Line("Release downloads prepare bundled tools as needed.")
	case commandDocs:
		ui.Line("  crake docs")
	case commandInit:
		ui.Line("  crake init [<name>] [--debug]")
		ui.Blank()
		ui.Section("Options")
		ui.Row("--debug", "Show installer output")
		ui.Row("-h, --help", "Show help")
	case commandConnections:
		ui.Line("  crake connections [<connection>] [--project <name>] [--offline]")
		ui.Blank()
		ui.Section("Options")
		ui.Row("--project", "Select a generated app from the checkout")
		ui.Row("--offline", "Show local configuration without live checks")
		ui.Row("-h, --help", "Show help")
	default:
		ui.Line("  crake <command> [options]")
		ui.Blank()
		ui.Section("Commands")
		ui.Row("init", "Create or resume a project")
		ui.Row("connections", "Check all or one connection")
		ui.Row("tools", "Prepare pinned provider tools manually")
		ui.Row("docs", "Print the bundled provider docs directory")
	}
	if command != commandInit && command != commandConnections && command != commandTools && command != commandDocs {
		ui.Blank()
		ui.Section("Options")
		ui.Row("-h, --help", "Show help")
	}
	ui.Blank()
	anchor := "#quick-start"
	switch command {
	case commandTools, commandDocs:
		anchor = "#managed-tools-and-offline-docs"
	case commandConnections:
		anchor = "#connection-status"
	case commandInit:
		anchor = "#guided-init"
	}
	ui.Row("Docs", projectDocs+anchor)
}
