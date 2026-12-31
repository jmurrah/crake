package initapp

import (
	"context"
	"io"

	"charm.land/huh/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
)

func installProgress(out io.Writer, animated, color bool) func(context.Context, string, func(context.Context) (string, error)) error {
	return func(ctx context.Context, label string, work func(context.Context) (string, error)) error {
		var message string
		var err error
		ui := terminal.New(out)
		if animated {
			message, err = runSpinner(ctx, out, label, color, work)
		} else {
			ui.Step(label + "...")
			message, err = work(ctx)
		}
		if err == nil && message != "" {
			ui.Success(message)
		}
		return err
	}
}

func runSpinner(ctx context.Context, out io.Writer, label string, color bool, work func(context.Context) (string, error)) (string, error) {
	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	progress := spinner.New().Title(label).WithInput(nil).WithOutput(out).Context(workCtx)
	progress.WithTheme(spinner.ThemeFunc(func(dark bool) *spinner.Styles {
		styles := &spinner.Styles{}
		if color {
			styles.Spinner = lipgloss.NewStyle().Foreground(terminal.Accent(dark))
		}
		return styles
	}))

	var message string
	var workErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		message, workErr = work(workCtx)
	}()
	renderErr := progress.Action(func() { <-done }).Run()
	cancel()
	// Wait for the subprocess to exit before the workflow can touch its files.
	<-done
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if renderErr != nil {
		return "", renderErr
	}
	return message, workErr
}
