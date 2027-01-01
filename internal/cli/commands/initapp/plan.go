package initapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/huh/v2"

	"github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

var errResume = errors.New("unfinished setup")

type planStep struct {
	show func() bool
	run  func() error
}

func (w wizard) plan(ctx context.Context, root, name string, setup *initproject.Setup) (initproject.Plan, string, error) {
	config := nextjs.DefaultConfig()
	stack, database, hosting := nextOption, noneOption, noneOption
	aliasMode, deployment := "default", deployNow
	var databaseClient *supabase.Client
	var hostingSession *vercel.Session
	var organization, region, team, teamSlug string
	var plan initproject.Plan
	var receipt string
	var needsHostingName bool

	pick := func(title string, value *string, options ...huh.Option[string]) func() error {
		return func() error { return settingSelect(ctx, w, title, value, true, options...) }
	}
	toggle := func(title string, value *bool) func() error {
		return func() error { return settingToggle(ctx, w, title, value) }
	}
	hasDatabase := func() bool { return database == supabaseOption }
	hasHosting := func() bool { return hosting == vercelOption }

	w.ui.Section("Create a project")
	steps := []planStep{
		{nil, func() error {
			var pending bool
			err := settingInput(ctx, w, "Project name", &name, false, false, func(value string) error {
				err := validateName(root, value, false)
				pending = errors.Is(err, errResume)
				if pending {
					return nil
				}
				return err
			})
			if err != nil || !pending {
				return err
			}
			plan = initproject.Plan{Name: strings.TrimSpace(name)}
			_, receipt, err = initproject.Paths(root, plan.Name)
			if err != nil {
				return err
			}
			return errResume
		}},
		{nil, pick("Tech stack", &stack, huh.NewOption("Next.js", nextOption))},
		{nil, pick("Language", &config.Language, huh.NewOption("TypeScript", nextjs.TypeScript), huh.NewOption("JavaScript", nextjs.JavaScript))},
		{nil, pick("Package manager", &config.PackageManager, huh.NewOption("npm", nextjs.NPM), huh.NewOption("pnpm", nextjs.PNPM),
			huh.NewOption("Yarn", nextjs.Yarn), huh.NewOption("Bun", nextjs.Bun))},
		{nil, pick("Linter", &config.Linter, huh.NewOption("ESLint", nextjs.ESLint), huh.NewOption("Biome", nextjs.Biome), huh.NewOption("None", nextjs.NoLinter))},
		{nil, toggle("Enable React Compiler?", &config.ReactCompiler)},
		{nil, toggle("Include Tailwind CSS?", &config.Tailwind)},
		{nil, toggle("Put app code in src/?", &config.SourceDirectory)},
		{nil, toggle("Enable Cache Components?", &config.CacheComponents)},
		{nil, pick("Import alias", &aliasMode, huh.NewOption("@/*", "default"), huh.NewOption("Custom alias", "custom"))},
		{func() bool { return aliasMode == "custom" }, func() error {
			return settingInput(ctx, w, "Custom import alias", &config.ImportAlias, false, true, func(value string) error {
				candidate := config
				candidate.ImportAlias = strings.TrimSpace(value)
				return candidate.Validate()
			})
		}},
		{nil, pick("Database", &database, huh.NewOption("None", noneOption), huh.NewOption("Supabase", supabaseOption))},
		{nil, pick("Hosting", &hosting, huh.NewOption("None", noneOption), huh.NewOption("Vercel", vercelOption))},
		{hasHosting, pick("Vercel deployment", &deployment,
			huh.NewOption("Deploy to Production", deployNow), huh.NewOption("Deploy manually later", skipDeployment))},
		{func() bool {
			needsHostingName = needsHostingName || vercel.ValidateProjectName(strings.TrimSpace(name)) != nil
			return hasHosting() && needsHostingName
		}, func() error {
			return settingInput(ctx, w, "Project name for Vercel", &name, false, true, func(value string) error {
				return validateName(root, value, true)
			})
		}},
		{hasDatabase, func() error {
			if databaseClient == nil {
				w.ui.Section("Connect Supabase")
				var err error
				databaseClient, err = w.databaseSession(ctx)
				if err != nil {
					return err
				}
			}
			organizations, err := databaseClient.Organizations(ctx)
			if err != nil {
				return err
			}
			var options []huh.Option[string]
			for _, org := range organizations {
				if org.Slug != "" {
					options = append(options, huh.NewOption(fmt.Sprintf("%s (%s)", org.Name, org.Slug), org.Slug))
				}
			}
			return settingSelect(ctx, w, "Supabase organization", &organization, true, options...)
		}},
		{hasDatabase, func() error {
			regions, err := databaseClient.Regions(ctx, organization)
			if err != nil {
				return err
			}
			var options []huh.Option[string]
			for _, entry := range regions {
				if entry.Code != "" {
					options = append(options, huh.NewOption(fmt.Sprintf("%s (%s)", entry.Name, entry.Code), entry.Code))
				}
			}
			return settingSelect(ctx, w, "Supabase project region", &region, true, options...)
		}},
		{hasHosting, func() error {
			if hostingSession == nil {
				w.ui.Section("Connect Vercel")
				var err error
				hostingSession, err = w.hostingSession(ctx)
				if err != nil {
					return err
				}
			}
			teams, err := hostingSession.Teams(ctx)
			if err != nil {
				return err
			}
			var options []huh.Option[string]
			for _, entry := range teams {
				options = append(options, huh.NewOption(fmt.Sprintf("%s (%s)", entry.Name, entry.Slug), entry.ID))
			}
			if err := settingSelect(ctx, w, "Vercel team", &team, true, options...); err != nil {
				return err
			}
			teamSlug = ""
			for _, entry := range teams {
				if entry.ID == team {
					teamSlug = entry.Slug
					break
				}
			}
			return nil
		}},
		{nil, func() error {
			selectedConfig := config
			if aliasMode == "default" {
				selectedConfig.ImportAlias = nextjs.DefaultConfig().ImportAlias
			} else {
				selectedConfig.ImportAlias = strings.TrimSpace(config.ImportAlias)
			}
			plan = initproject.Plan{Name: strings.TrimSpace(name), Next: selectedConfig}
			setup.Database, setup.Hosting = nil, nil
			if hasDatabase() {
				setup.Database = databaseClient
				plan.Organization, plan.Region = organization, region
			}
			if hasHosting() {
				setup.Hosting = hostingSession
				plan.Team, plan.TeamSlug = team, teamSlug
				plan.DeployNow = deployment == deployNow
			}
			destination, selectedReceipt, err := w.availableName(ctx, root, &plan, *setup)
			receipt = selectedReceipt
			name = plan.Name
			if err != nil {
				return err
			}
			return w.review(ctx, plan, destination)
		}},
	}

	for index, direction := 0, 1; index >= 0 && index < len(steps); {
		step := steps[index]
		if step.show != nil && !step.show() {
			index += direction
			continue
		}
		switch err := step.run(); {
		case errors.Is(err, errBack):
			direction = -1
		case err != nil:
			return plan, receipt, err
		default:
			direction = 1
		}
		index += direction
	}
	if receipt == "" {
		return plan, "", errCancelled
	}
	return plan, receipt, nil
}

func validateName(root, name string, hosting bool) error {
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
				return errResume
			}
			return fmt.Errorf("A project already exists at %s. Choose another name.", destination)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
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
		if err := settingInput(ctx, w, "Choose a different project name", &plan.Name, false, true, func(name string) error {
			return validateName(root, name, setup.Hosting != nil)
		}); err != nil {
			return "", "", err
		}
	}
}
