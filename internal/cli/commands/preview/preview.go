package preview

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jmurrah/crake/internal/cli/internal/command"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/workflows/preview"
)

const connectionFlag = "--connection"

func Run(ctx context.Context, args []string, root string, stdout, stderr io.Writer) error {
	const usage = "expected crake preview <name> [--connection <connection>] [--resume]"
	if len(args) == 0 || args[0] == "" || strings.HasPrefix(args[0], "-") {
		return command.UsageError(usage)
	}
	var connection string
	var resume bool
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case command.ResumeFlag:
			if resume {
				return command.UsageError(usage)
			}
			resume = true
		case connectionFlag:
			if connection != "" || i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				return command.UsageError(usage)
			}
			i++
			connection = args[i]
		default:
			return command.UsageError(usage)
		}
	}
	previewURL, err := preview.Run(ctx, root, args[0], connection, resume, os.Getenv, terminal.New(stderr).Step)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, previewURL)
	return nil
}
