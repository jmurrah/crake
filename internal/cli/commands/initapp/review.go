package initapp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"charm.land/huh/v2"
	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func (w wizard) review(ctx context.Context, plan initproject.Plan, destination string) error {
	var summary bytes.Buffer
	ui := terminal.New(&summary)
	ui.Blank()
	ui.Section("Review project")
	ui.Blank()
	ui.Row("Local app", destination)
	ui.Row(stackPrompt, "Next.js")
	config := plan.Next
	ui.Row(languagePrompt, config.Language)
	ui.Row(packageManagerPrompt, config.PackageManager)
	ui.Row(linterPrompt, config.Linter)
	ui.Row(aliasPrompt, config.ImportAlias)
	ui.Row("React Compiler", yesNo(config.ReactCompiler))
	ui.Row("Tailwind CSS", yesNo(config.Tailwind))
	ui.Row("src/ directory", yesNo(config.SourceDirectory))
	ui.Row("Cache Components", yesNo(config.CacheComponents))
	if plan.Organization == "" {
		ui.Row(databasePrompt, "None")
	} else {
		ui.Row(databasePrompt, fmt.Sprintf("Create Supabase project %q in %s (%s)", plan.Name, plan.Organization, plan.Region))
		if os.Getenv(supabase.PasswordEnv) == "" {
			ui.Row("Database password", "Generated and discarded. Reset in Supabase if needed.")
		}
	}
	if plan.Team == "" {
		ui.Row(hostingPrompt, "None")
	} else {
		ui.Row(hostingPrompt, fmt.Sprintf("Create Vercel project %q on %s", plan.Name, plan.Team))
		if plan.DeployNow {
			ui.Row("Deployment", "Production")
		} else {
			ui.Row("Deployment", "Manual")
		}
	}

	if w.plain == nil {
		ui.Blank()
	}
	fmt.Fprint(w.output, summary.String())

	if w.plain != nil {
		choice := createOption
		if err := settingSelect(ctx, w, createPrompt, &choice, true,
			reviewOptions...); err != nil {
			return err
		}
		if choice == createOption {
			return nil
		}
		return errCancelled
	}
	choice := true
	if err := w.runForm(ctx, true, huh.NewGroup(huh.NewConfirm().Title(createPrompt).Affirmative(createLabel).Negative(cancelLabel).Value(&choice))); err != nil {
		if errors.Is(err, errBack) {
			w.cursor.clearPrinted(summary.String())
		}
		return err
	}
	if !choice {
		return errCancelled
	}
	return nil
}

func yesNo(value bool) string {
	if value {
		return yesLabel
	}
	return noLabel
}

func (w wizard) resourceLinks(ctx context.Context, state *initproject.State, setup initproject.Setup, local bool) {
	if !local && state.DatabaseRef == "" && state.HostingProject == "" && state.DeploymentURL == "" {
		return
	}
	w.ui.Blank()
	if local {
		localPath := filepath.ToSlash(state.Destination())
		if !strings.HasPrefix(localPath, "/") {
			localPath = "/" + localPath
		}
		w.ui.Row("Local app", (&url.URL{Scheme: "file", Path: localPath}).String())
	}
	if state.DatabaseRef != "" {
		w.ui.Row("Supabase", supabase.ProjectDashboardURL(state.DatabaseRef))
	}
	if state.HostingProject != "" {
		slug := state.TeamSlug
		if slug == "" && setup.Hosting != nil {
			teams, _ := setup.Hosting.Teams(ctx)
			for _, team := range teams {
				if team.ID == state.Team {
					slug = team.Slug
					break
				}
			}
		}
		if link := vercel.ProjectDashboardURL(slug, state.Name); link != "" {
			w.ui.Row("Vercel", link)
		} else {
			w.ui.Row("Vercel project", state.HostingProject)
		}
	}
	if state.DeploymentURL != "" {
		w.ui.Row("Live URL", state.DeploymentURL)
	}
}
