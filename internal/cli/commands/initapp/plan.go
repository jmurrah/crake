package initapp

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/huh/v2"
	"github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

func (w wizard) plan(ctx context.Context, root, name string, setup *initproject.Setup) (initproject.Plan, string, error) {
	config := nextjs.DefaultConfig()
	stack, database, hosting := nextOption, noneOption, noneOption
	aliasMode, deployment := defaultAliasOption, deployNow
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
		{run: func() error {
			var pending bool
			err := settingInput(ctx, w, namePrompt, &name, false, false, func(value string) error {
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
		{run: pick(stackPrompt, &stack, stackOptions...)},
		{run: pick(languagePrompt, &config.Language, languageOptions...)},
		{run: pick(packageManagerPrompt, &config.PackageManager, packageManagerOptions...)},
		{run: pick(linterPrompt, &config.Linter, linterOptions...)},
		{run: toggle(compilerPrompt, &config.ReactCompiler)},
		{run: toggle(tailwindPrompt, &config.Tailwind)},
		{run: toggle(sourcePrompt, &config.SourceDirectory)},
		{run: toggle(cachePrompt, &config.CacheComponents)},
		{run: pick(aliasPrompt, &aliasMode, aliasOptions...)},
		{show: func() bool { return aliasMode == customAliasOption }, run: func() error {
			return settingInput(ctx, w, customAliasPrompt, &config.ImportAlias, false, true, func(value string) error {
				candidate := config
				candidate.ImportAlias = strings.TrimSpace(value)
				return candidate.Validate()
			})
		}},
		{run: pick(databasePrompt, &database, databaseOptions...)},
		{run: pick(hostingPrompt, &hosting, hostingOptions...)},
		{show: hasHosting, run: pick(deploymentPrompt, &deployment, deploymentOptions...)},
		{show: func() bool {
			needsHostingName = needsHostingName || vercel.ValidateProjectName(strings.TrimSpace(name)) != nil
			return hasHosting() && needsHostingName
		}, run: func() error {
			return settingInput(ctx, w, hostingNamePrompt, &name, false, true, func(value string) error {
				return validateName(root, value, true)
			})
		}},
		{show: hasDatabase, run: func() error {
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
					options = append(options, huh.NewOption(fmt.Sprintf(providerChoiceFormat, org.Name, org.Slug), org.Slug))
				}
			}
			return settingSelect(ctx, w, organizationPrompt, &organization, true, options...)
		}},
		{show: hasDatabase, run: func() error {
			regions, err := databaseClient.Regions(ctx, organization)
			if err != nil {
				return err
			}
			var options []huh.Option[string]
			for _, entry := range regions {
				if entry.Code != "" {
					options = append(options, huh.NewOption(fmt.Sprintf(providerChoiceFormat, entry.Name, entry.Code), entry.Code))
				}
			}
			return settingSelect(ctx, w, regionPrompt, &region, true, options...)
		}},
		{show: hasHosting, run: func() error {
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
				options = append(options, huh.NewOption(fmt.Sprintf(providerChoiceFormat, entry.Name, entry.Slug), entry.ID))
			}
			if err := settingSelect(ctx, w, teamPrompt, &team, true, options...); err != nil {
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
		{run: func() error {
			selectedConfig := config
			if aliasMode == defaultAliasOption {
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
