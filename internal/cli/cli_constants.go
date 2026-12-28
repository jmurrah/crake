package cli

import "github.com/jmurrah/crake/internal/scaffold"

const (
	commandInit = "init"
	commandHelp = "help"

	flagHelpShort = "-h"
	flagHelpLong  = "--help"

	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2

	usage = "Usage: crake " + commandInit + " <name>\n\nCreates the app in the current directory, or in " + scaffold.LocalTestAppsDir + "/ from the Crake repo root.\n"
)
