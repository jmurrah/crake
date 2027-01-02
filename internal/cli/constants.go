package cli

const (
	commandTools    = "tools"
	commandDocs     = "docs"
	subcommandSetup = "setup"

	commandInit        = "init"
	commandHelp        = "help"
	commandConnections = "connections"

	flagHelpShort = "-h"
	flagHelpLong  = "--help"

	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2

	projectDocs = "https://github.com/jmurrah/crake/blob/main/README.md"
)

const (
	rootUsage           = "crake <command> [options]"
	toolsUsage          = "crake tools setup <supabase|vercel>... [--debug]"
	docsUsage           = "crake docs"
	toolsSelectionUsage = "select tools with crake tools setup <tool>..."
	helpFlags           = flagHelpShort + ", " + flagHelpLong
	quickStartAnchor    = "#quick-start"
	toolsAnchor         = "#managed-tools-and-offline-docs"
	connectionsAnchor   = "#connection-status"
	guidedInitAnchor    = "#guided-init"
)
