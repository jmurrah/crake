package initapp

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/jmurrah/crake/internal/cli/internal/command"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	supabasescaffold "github.com/jmurrah/crake/internal/scaffold/providers/supabase"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func Run(ctx context.Context, args []string, root string, input *os.File, stdout, stderr io.Writer) error {
	debugAt := slices.Index(args, command.DebugFlag)
	debug := debugAt >= 0
	if debug {
		args = slices.Delete(slices.Clone(args), debugAt, debugAt+1)
	}
	if len(args) == 1 && args[0] == command.CheckFlag {
		if err := initPreflight(ctx, "", false, nil, stderr); err != nil {
			return err
		}
		fmt.Fprintln(stdout, "Supabase settings verified")
		return nil
	}
	interactive := input != nil && os.Getenv("TERM") != "dumb"
	install := nextjs.InstallOutput{Run: installProgress(stderr, interactive && !debug, os.Getenv("NO_COLOR") == "")}
	if debug {
		install.Log = stderr
	}
	if input != nil && (len(args) == 0 || (len(args) == 1 && !strings.HasPrefix(args[0], "-"))) {
		var name string
		if len(args) != 0 {
			name = args[0]
		}
		return guided(ctx, root, name, false, input, stdout, stderr, install)
	}
	resume := len(args) >= 2 && len(args) <= 3 && args[1] == command.ResumeFlag
	var recoveryRef string
	if resume && len(args) == 3 {
		recoveryRef = args[2]
		if recoveryRef == "" {
			return command.UsageError("expected a Supabase recovery ref after --resume")
		}
	}
	if (len(args) != 1 && !resume) || args[0] == "" {
		return command.UsageError("init requires exactly one project name")
	}
	name := args[0]
	if strings.HasPrefix(name, "-") {
		return command.UsageError(fmt.Sprintf("unknown option %q", name))
	}

	_, receipt, err := initproject.Paths(root, name)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(receipt); err == nil {
		if !resume || input == nil || recoveryRef != "" {
			return command.UsageError(fmt.Sprintf("resume the recorded guided setup from a terminal with crake init %s --resume", name))
		}
		return guided(ctx, root, name, true, input, stdout, stderr, install)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var prompt *initPrompt
	if input != nil {
		prompt = &initPrompt{terminal: input, reader: bufio.NewReader(input), output: stderr}
	}
	preflight := func() error { return initPreflight(ctx, name, resume, prompt, stderr) }
	destination, err := supabasescaffold.Init(ctx, root, name, resume, recoveryRef, os.Getenv, terminal.New(stderr).Step, install, preflight)
	if err != nil {
		return err
	}

	fmt.Fprintln(stdout, destination)
	return nil
}
