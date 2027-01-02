package cli

import (
	"io"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/integrations"
)

func printInstallHelp(out io.Writer, help *integrations.InstallRequired) {
	ui := terminal.New(out)
	ui.Error(help.Title)
	ui.Blank()
	for i, command := range help.Commands {
		label := ""
		if i == 0 {
			label = help.Action
		}
		ui.Row(label, command)
	}
	ui.Row("Docs", help.Docs)
	if help.Instructions != "" {
		ui.Blank()
		ui.Line("  " + help.Instructions)
	}
	if help.NextCommand != "" {
		ui.Blank()
		ui.Row("Then", help.NextCommand)
		ui.Row("Docs", help.NextDocs)
	}
	if help.Note != "" {
		ui.Blank()
		ui.Line("  " + help.Note)
	}
}
