package initapp

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func guided(ctx context.Context, root, name string, input *os.File, stderr io.Writer, install nextjs.InstallOutput) error {
	w := wizard{input: input, output: stderr, ui: terminal.New(stderr)}
	if terminal.IsDumb() || os.Getenv(plainPromptsEnv) == plainPromptsEnabled {
		w.plain = bufio.NewReader(input)
	} else {
		w.cursor = newFormCursor(input, stderr)
	}
	defer w.cursor.restore()
	state, setup, release, err := w.prepare(ctx, root, name, install)
	w.cursor.restore()
	if err != nil {
		return err
	}
	defer release()
	if err := w.run(ctx, state, setup); err != nil {
		return err
	}
	w.ui.Success("Project created")
	w.resourceLinks(ctx, state, setup, true)
	return nil
}

func (w wizard) prepare(ctx context.Context, root, name string, install nextjs.InstallOutput) (*initproject.State, initproject.Setup, func(), error) {
	setup := initproject.Setup{
		Root: root, Install: install, Progress: w.ui.Step, DatabasePassword: os.Getenv(supabase.PasswordEnv),
	}
	plan, receipt, err := w.plan(ctx, root, name, &setup)
	resume := errors.Is(err, errResume)
	if err != nil && !resume {
		return nil, setup, nil, err
	}
	if !resume && plan.Organization == "" && plan.Team == "" {
		state, err := initproject.New(root, plan)
		return state, setup, func() {}, err
	}
	release, err := initproject.Reserve(receipt)
	if err != nil {
		return nil, setup, nil, err
	}
	var state *initproject.State
	if resume {
		state, err = initproject.Load(root, plan.Name)
		if err == nil {
			w.ui.Row("Unfinished setup", state.Destination())
			for _, resource := range state.Resources() {
				w.ui.Step(resource)
			}
			if state.Organization != "" && state.DatabaseRef == "" && !state.CleanupStarted {
				w.ui.Row("Supabase organization", state.Organization+" ("+state.Region+")")
			}
			if state.Team != "" && state.HostingProject == "" && !state.CleanupStarted {
				w.ui.Row("Vercel team", state.Team)
			}
			if state.DeployNow && !state.CleanupStarted {
				w.ui.Step("Continuing may deploy the local app to Production.")
			}
			if !state.CleanupStarted && len(state.Resources()) > 0 {
				choice, choiceErr := w.selectOne(ctx, unfinishedPrompt, unfinishedOptions)
				err = choiceErr
				if err == nil && choice == keepOption {
					err = errCancelled
				}
				if err == nil && choice == cleanupOption {
					state.CleanupStarted = true
				}
			} else if !state.CleanupStarted {
				err = w.confirm(ctx, resumePrompt, "Continue", "Cancel")
			}
		}
		if err == nil {
			err = w.resumeAccounts(ctx, state, &setup)
		}
	} else {
		state, err = initproject.New(root, plan)
	}
	if err != nil {
		release()
		return nil, setup, nil, err
	}
	return state, setup, release, nil
}
