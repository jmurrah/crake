package initapp

import (
	"context"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/jmurrah/crake/internal/cli/internal/command"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func Run(ctx context.Context, args []string, root string, input *os.File, stderr io.Writer) error {
	debug := slices.Contains(args, command.DebugFlag)
	if debug {
		index := slices.Index(args, command.DebugFlag)
		args = slices.Delete(slices.Clone(args), index, index+1)
	}
	var name string
	if len(args) > 0 {
		name = args[0]
		if name == "" || strings.HasPrefix(name, "-") || len(args) != 1 {
			return command.UsageError("expected crake init [<name>] [--debug]")
		}
		if _, _, err := initproject.Paths(root, name); err != nil {
			return err
		}
	}
	if input == nil {
		return command.UsageError("guided init requires interactive input; run it from a terminal")
	}
	install := nextjs.InstallOutput{}
	if debug {
		install.Log = stderr
	}
	return guided(ctx, root, name, input, stderr, install)
}
