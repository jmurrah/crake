package initapp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

const (
	noneOption     = "none"
	nextOption     = "nextjs"
	supabaseOption = "supabase"
	vercelOption   = "vercel"
	skipDeployment = "skip"
	deployNow      = "deploy"
	keepOption     = "keep"
	retryOption    = "retry"
	cleanupOption  = "cleanup"
	guidedDocs     = "https://github.com/jmurrah/crake#guided-init"
)

var errCancelled = errors.New("project setup cancelled")

type wizard struct {
	input  *os.File
	output io.Writer
	ui     terminal.Printer
}

func guided(ctx context.Context, root, name string, resume bool, input *os.File, stdout, stderr io.Writer, install nextjs.InstallOutput) error {
	w := wizard{input: input, output: stderr, ui: terminal.New(stderr)}
	state, setup, release, err := w.prepare(ctx, root, name, resume, install)
	if err != nil {
		return err
	}
	defer release()
	if err := w.run(ctx, state, setup); err != nil {
		return err
	}
	w.ui.Success("Created " + state.Destination())
	if state.DatabaseRef != "" {
		w.ui.Row("Supabase project", state.DatabaseRef+" · "+setupResult(state.ConfiguresDatabase()))
	}
	if state.HostingProject != "" {
		w.ui.Row("Vercel project", state.HostingProject+" · "+setupResult(state.ConfiguresHosting()))
	}
	if (state.DatabaseRef != "" && !state.ConfiguresDatabase()) || (state.HostingProject != "" && !state.ConfiguresHosting()) {
		w.ui.Step("See resources in platform.yaml for manual setup.")
	}
	if state.DeploymentURL != "" {
		w.ui.Success("Vercel Production is ready")
		w.ui.Row("Live URL", state.DeploymentURL)
	}
	fmt.Fprintln(stdout, state.Destination())
	return nil
}

func setupResult(configured bool) string {
	if configured {
		return "App configured"
	}
	return "Manual setup selected"
}

func (w wizard) setupMode(ctx context.Context, title string) (initproject.SetupMode, error) {
	mode, err := w.selectOne(ctx, title, []huh.Option[string]{
		huh.NewOption("Create and configure now", string(initproject.ConfigureNow)),
		huh.NewOption("Create only · I’ll configure the app", string(initproject.CreateOnly)),
		huh.NewOption("Skip this provider", noneOption),
	})
	if mode == noneOption {
		return "", err
	}
	return initproject.SetupMode(mode), err
}

func (w wizard) prepare(ctx context.Context, root, name string, resume bool, install nextjs.InstallOutput) (*initproject.State, initproject.Setup, func(), error) {
	setup := initproject.Setup{
		Root: root, Install: install, Progress: w.ui.Step, DatabasePassword: os.Getenv(supabase.PasswordEnv),
	}
	if resume {
		_, receipt, err := initproject.Paths(root, name)
		if err != nil {
			return nil, setup, nil, err
		}
		release, err := initproject.Reserve(receipt)
		if err != nil {
			return nil, setup, nil, err
		}
		state, err := initproject.Load(root, name)
		if err == nil {
			err = w.resumeAccounts(ctx, state, &setup)
		}
		if err != nil {
			release()
			return nil, setup, nil, err
		}
		return state, setup, release, nil
	}

	plan, database, hosting, err := w.choices(ctx, root, name)
	if err != nil {
		return nil, setup, nil, err
	}
	plan.Name = strings.TrimSpace(plan.Name)
	if hosting == vercelOption {
		if err := vercel.ValidateProjectName(plan.Name); err != nil {
			w.ui.Failure(err.Error())
			if err := w.form(ctx, huh.NewGroup(nameInput(root, &plan.Name, true))); err != nil {
				return nil, setup, nil, err
			}
			plan.Name = strings.TrimSpace(plan.Name)
		}
	}
	if database == supabaseOption {
		if err := w.databaseTarget(ctx, &plan, &setup); err != nil {
			return nil, setup, nil, err
		}
	}
	if hosting == vercelOption {
		if err := w.hostingTarget(ctx, &plan, &setup); err != nil {
			return nil, setup, nil, err
		}
	}
	destination, receipt, err := w.availableName(ctx, root, &plan, setup)
	if err != nil {
		return nil, setup, nil, err
	}
	if err := w.review(ctx, plan, destination); err != nil {
		return nil, setup, nil, err
	}
	release, err := initproject.Reserve(receipt)
	if err != nil {
		return nil, setup, nil, err
	}
	state, err := initproject.New(root, plan)
	if err != nil {
		release()
		return nil, setup, nil, err
	}
	return state, setup, release, nil
}

func (w wizard) form(ctx context.Context, groups ...*huh.Group) error {
	theme := huh.ThemeFunc(func(dark bool) *huh.Styles {
		styles := huh.ThemeBase(dark)
		accent := lipgloss.NewStyle()
		if os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
			accent = accent.Foreground(terminal.Accent(dark))
		}
		for _, field := range []*huh.FieldStyles{&styles.Focused, &styles.Blurred} {
			field.Base = lipgloss.NewStyle().PaddingLeft(2)
			field.Title = lipgloss.NewStyle().Bold(true)
			field.SelectSelector = accent.SetString("● ")
			field.UnselectedOption = field.UnselectedOption.Transform(func(text string) string { return "○ " + text })
			field.FocusedButton = lipgloss.NewStyle().Bold(true).Padding(0, 2).MarginRight(1)
			field.BlurredButton = lipgloss.NewStyle().Padding(0, 2).MarginRight(1)
		}
		styles.Group.Title = lipgloss.NewStyle().Bold(true)
		return styles
	})
	err := huh.NewForm(groups...).WithInput(w.input).WithOutput(w.output).WithTheme(theme).
		WithAccessible(os.Getenv("TERM") == "dumb" || os.Getenv("CRAKE_PLAIN_PROMPTS") == "1").
		RunWithContext(ctx)
	if errors.Is(err, huh.ErrUserAborted) {
		return errCancelled
	}
	return err
}

func (w wizard) choices(ctx context.Context, root, name string) (initproject.Plan, string, string, error) {
	plan := initproject.Plan{Name: name}
	stack, database, hosting := nextOption, noneOption, noneOption
	w.ui.Section("Create a project")
	err := w.form(ctx,
		huh.NewGroup(nameInput(root, &plan.Name, false)),
		huh.NewGroup(huh.NewSelect[string]().Title("Tech stack").Options(
			huh.NewOption("Next.js · App Router, TypeScript, npm", nextOption)).Value(&stack)),
		huh.NewGroup(huh.NewSelect[string]().Title("Database").Options(
			huh.NewOption("None", noneOption),
			huh.NewOption("Supabase · Hosted Postgres", supabaseOption)).
			Description("You’ll sign in after choosing your services.").Value(&database)),
		huh.NewGroup(huh.NewSelect[string]().Title("Hosting").Options(
			huh.NewOption("None", noneOption),
			huh.NewOption("Vercel · Next.js hosting", vercelOption)).
			Description("You’ll sign in to the services you select.").Value(&hosting)),
	)
	return plan, database, hosting, err
}

func nameInput(root string, name *string, hosting bool) *huh.Input {
	return huh.NewInput().Title("Project name").Value(name).Validate(func(name string) error {
		name = strings.TrimSpace(name)
		if hosting {
			if err := vercel.ValidateProjectName(name); err != nil {
				return err
			}
		}
		destination, receipt, err := initproject.Paths(root, name)
		if err != nil {
			return err
		}
		for _, path := range []string{receipt, destination} {
			if _, err := os.Lstat(path); err == nil {
				if path == receipt {
					return fmt.Errorf("An init attempt already exists. Use crake init %s --resume or choose another name.", strings.TrimSpace(name))
				}
				return fmt.Errorf("A project already exists at %s. Choose another name.", destination)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		return nil
	})
}

func (w wizard) availableName(ctx context.Context, root string, plan *initproject.Plan, setup initproject.Setup) (string, string, error) {
	for {
		plan.Name = strings.TrimSpace(plan.Name)
		conflict := ""
		if setup.Database != nil {
			exists, err := setup.Database.ProjectNamed(ctx, plan.Organization, plan.Name)
			if err != nil {
				return "", "", err
			}
			if exists {
				conflict = "Supabase"
			}
		}
		if setup.Hosting != nil && conflict == "" {
			exists, err := setup.Hosting.ProjectNamed(ctx, plan.Team, plan.Name)
			if err != nil {
				return "", "", err
			}
			if exists {
				conflict = "Vercel"
			}
		}
		if conflict == "" {
			return initproject.Paths(root, plan.Name)
		}
		w.ui.Failure(fmt.Sprintf("%s already has a project named %q in the selected account. Choose another name.", conflict, plan.Name))
		if err := w.form(ctx, huh.NewGroup(nameInput(root, &plan.Name, setup.Hosting != nil))); err != nil {
			return "", "", err
		}
	}
}

func (w wizard) review(ctx context.Context, plan initproject.Plan, destination string) error {
	w.ui.Section("Review before creating")
	w.ui.Row("Project", destination)
	w.ui.Row("Tech stack", "Next.js")
	if plan.Organization == "" {
		w.ui.Row("Database", "None")
	} else {
		w.ui.Row("Database", fmt.Sprintf("New Supabase project %s / %s (%s)", plan.Organization, plan.Name, plan.Region))
		if plan.ConfiguresDatabase() {
			w.ui.Step("Configure the local app and verify its database connection.")
		} else {
			w.ui.Step("Create the database project for manual setup.")
		}
	}
	if plan.Team == "" {
		w.ui.Row("Hosting", "None")
	} else {
		w.ui.Row("Hosting", fmt.Sprintf("New Vercel project %s / %s", plan.Team, plan.Name))
		if plan.ConfiguresHosting() {
			w.ui.Step("Configure the app's Vercel connection.")
			if plan.ConfiguresDatabase() {
				w.ui.Step("Set the public Supabase configuration in Vercel Production.")
			}
		} else {
			w.ui.Step("Create the hosting project for manual setup.")
		}
		if plan.DeploysHosting() {
			w.ui.Row("Deployment", "Publish the first Production deployment")
		} else {
			w.ui.Row("Deployment", "Skip for now")
		}
	}
	if plan.Organization != "" || plan.Team != "" {
		w.ui.Step("Cloud charges depend on the selected provider plans and usage. Review the plans before continuing.")
	}
	return w.confirm(ctx, "Create the project?", "Create", "Cancel")
}

func (w wizard) confirm(ctx context.Context, title, yes, no string) error {
	choice := false
	if err := w.form(ctx, huh.NewGroup(huh.NewConfirm().Title(title).Affirmative(yes).Negative(no).Value(&choice))); err != nil {
		return err
	}
	if !choice {
		return errCancelled
	}
	return nil
}

func (w wizard) selectOne(ctx context.Context, title string, options []huh.Option[string]) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("no available options for %s", title)
	}
	choice := options[0].Value
	err := w.form(ctx, huh.NewGroup(huh.NewSelect[string]().Title(title).Options(options...).Value(&choice).Height(10)))
	return choice, err
}

func (w wizard) run(ctx context.Context, state *initproject.State, setup initproject.Setup) error {
	var failure error
	for ctx.Err() == nil {
		if !state.CleanupStarted {
			failure = state.Run(ctx, setup)
			if failure == nil {
				return nil
			}
			w.ui.Failure(failure.Error())
		}
		w.ui.Row("Local destination", state.Destination())
		resources := state.Resources()
		for _, resource := range resources {
			w.ui.Step(resource)
		}
		if state.DatabasePending || state.HostingPending {
			w.ui.Step("A provider create request is unresolved. Check the provider dashboard for the selected project name.")
		}
		if ctx.Err() != nil {
			break
		}
		options := []huh.Option[string]{huh.NewOption("Stop and keep resources", keepOption)}
		if !state.CleanupStarted {
			options = append(options, huh.NewOption("Retry failed step", retryOption))
		}
		if len(resources) != 0 || (state.CleanupStarted && !state.DatabasePending && !state.HostingPending) {
			options = append(options, huh.NewOption("Stop and delete recorded resources", cleanupOption))
		}
		choice, err := w.selectOne(ctx, "What would you like to do?", options)
		if err != nil {
			break
		}
		switch choice {
		case keepOption:
			return w.resumeHint(state, failure)
		case retryOption:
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
			if state.HasPartialApp() {
				w.ui.Error("Retry permanently removes the partial app and all files under " + state.Destination())
				if err := w.confirm(ctx, "Remove the partial app and retry scaffolding?", "Remove and retry", "Keep files"); err != nil {
					return w.resumeHint(state, failure)
				}
				if err := state.ResetPartialApp(); err != nil {
					return w.resumeHint(state, err)
				}
			}
		case cleanupOption:
			w.ui.Error("Deletion is permanent. It includes data, deployments, and any edits in the listed local directory.")
			if err := w.confirm(ctx, "Permanently delete the listed resources?", "Delete", "Keep resources"); err != nil {
				return w.resumeHint(state, failure)
			}
			if err := state.Cleanup(ctx, setup); err != nil {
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
	w.ui.Row("Resume", "crake init "+state.Name+" --resume")
	w.ui.Row("Docs", guidedDocs)
	return errors.Join(errors.New("setup stopped; progress was saved"), err)
}
