package cli

import (
	"io"

	"github.com/jmurrah/crake/internal/cli/commands/connection"
	"github.com/jmurrah/crake/internal/cli/commands/initapp"
	"github.com/jmurrah/crake/internal/cli/internal/command"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
)

func printHelp(out io.Writer, commandName string) {
	ui := terminal.New(out)
	ui.Section("Crake")
	ui.Line("Create and connect applications.")
	ui.Blank()
	ui.Section("Usage")
	switch commandName {
	case commandTools:
		ui.Line("  " + toolsUsage)
		ui.Line("Release downloads prepare bundled tools as needed.")
	case commandDocs:
		ui.Line("  " + docsUsage)
	case commandInit:
		ui.Line("  " + initapp.Usage)
		ui.Blank()
		ui.Section("Options")
		ui.Row(command.DebugFlag, "Show installer output")
		ui.Row(helpFlags, "Show help")
	case commandConnections:
		ui.Line("  " + connection.Usage)
		ui.Blank()
		ui.Section("Options")
		ui.Row(connection.ProjectFlag, "Select a generated app from the checkout")
		ui.Row(connection.OfflineFlag, "Show local configuration without live checks")
		ui.Row(helpFlags, "Show help")
	default:
		ui.Line("  " + rootUsage)
		ui.Blank()
		ui.Section("Commands")
		ui.Row(commandInit, "Create or resume a project")
		ui.Row(commandConnections, "Check all or one connection")
		ui.Row(commandTools, "Prepare pinned provider tools manually")
		ui.Row(commandDocs, "Print the bundled provider docs directory")
	}
	if !isKnownCommand(commandName) {
		ui.Blank()
		ui.Section("Options")
		ui.Row(helpFlags, "Show help")
	}
	ui.Blank()
	anchor := quickStartAnchor
	switch commandName {
	case commandTools, commandDocs:
		anchor = toolsAnchor
	case commandConnections:
		anchor = connectionsAnchor
	case commandInit:
		anchor = guidedInitAnchor
	}
	ui.Row("Docs", projectDocs+anchor)
}
