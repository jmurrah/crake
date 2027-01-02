package initapp

import (
	"context"
	"errors"
	"fmt"

	"charm.land/huh/v2"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func (w wizard) run(ctx context.Context, state *initproject.State, setup initproject.Setup) error {
	var failure error
	for ctx.Err() == nil {
		if !state.CleanupStarted {
			runSetup := setup
			progress, stage := creationProgress(w.output, w.cursor != nil && setup.Install.Log == nil, terminal.ColorEnabled(), state.Stages())
			runSetup.Stage = stage
			// The creation display owns progress for installer and cloud work.
			runSetup.Install.Run = progress.install
			failure = state.Run(ctx, runSetup)
			progress.close()
			if failure == nil {
				return nil
			}
			if !state.Started() {
				return failure
			}
			w.ui.Failure(failure.Error())
		}
		w.ui.Row("Local destination", state.Destination())
		resources := state.Resources()
		for _, resource := range resources {
			w.ui.Step(resource)
		}
		w.resourceLinks(ctx, state, setup, false)
		if state.PendingCreate != "" {
			w.ui.Step("A provider create request is unresolved. Check the provider dashboard for the selected project name.")
		}
		if ctx.Err() != nil {
			break
		}
		var options []huh.Option[string]
		if !state.CleanupStarted {
			options = append(options, huh.NewOption(retrySetupLabel, retryOption))
			if errors.Is(failure, initproject.ErrDeployment) {
				options = append(options, huh.NewOption(finishWithoutDeployLabel, skipDeployment))
			}
		}
		if len(resources) != 0 || (state.CleanupStarted && state.PendingCreate == "") {
			options = append(options, huh.NewOption(cleanupLabel, cleanupOption))
		}
		if len(options) == 0 {
			return fmt.Errorf("recorded cleanup is complete, but the %s create is unresolved; reconcile it in the selected provider dashboard and follow %s before removing the setup record", state.PendingCreate, guidedDocs)
		}
		choice, err := w.selectOne(ctx, recoveryPrompt, options)
		if err != nil {
			break
		}
		switch choice {
		case skipDeployment:
			if state.DeploymentAttempt != "" {
				w.ui.Step("A submitted deployment may still complete. Check Vercel for its status.")
			}
			if err := state.DeferDeployment(); err != nil {
				return err
			}
		case retryOption:
			var deployment *vercel.UnresolvedDeployment
			if errors.As(failure, &deployment) {
				w.ui.Error("A delayed deployment could still appear. Check the selected project in the Vercel dashboard.")
				if err := w.confirm(ctx, "I verified the previous deployment was not submitted", "Retry deployment", "Keep resources"); err != nil {
					return w.resumeHint(state, failure)
				}
				if err := state.AuthorizeDeploymentRetry(ctx, setup.Hosting, deployment); err != nil {
					return w.resumeHint(state, err)
				}
			}
			var uncertain *initproject.UnresolvedCreate
			if errors.As(failure, &uncertain) && !uncertain.Exists {
				w.ui.Error("A delayed create could still succeed. Check the selected provider dashboard before authorizing another request.")
				if err := w.confirm(ctx, "I verified the previous request created no project", "Retry create", "Keep resources"); err != nil {
					return w.resumeHint(state, failure)
				}
				if err := state.AuthorizeCreateRetry(uncertain); err != nil {
					return w.resumeHint(state, err)
				}
			}
		case cleanupOption:
			w.ui.Error("Deletion permanently removes cloud data and deployments. Local files stay in place.")
			if err := w.confirm(ctx, "Permanently delete the listed resources?", "Delete", "Keep resources"); err != nil {
				return w.resumeHint(state, failure)
			}
			if err := state.Cleanup(ctx, setup); err != nil {
				if !state.Started() {
					return err
				}
				failure = err
				w.ui.Failure(err.Error())
				continue
			}
			return fmt.Errorf("project setup stopped and cleanup completed")
		}
	}
	return w.resumeHint(state, errors.Join(failure, ctx.Err()))
}

func (w wizard) resumeHint(state *initproject.State, err error) error {
	if !state.Started() {
		return err
	}
	w.ui.Row("Resume", "crake init "+state.Name)
	w.ui.Row("Docs", guidedDocs)
	return errors.Join(errors.New("setup stopped; progress was saved"), err)
}
