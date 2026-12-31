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
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

const (
	signInOption = "login"
	tokenOption  = "token"
)

func (w wizard) secret(ctx context.Context, title string) (string, error) {
	var answer string
	err := w.form(ctx, huh.NewGroup(huh.NewInput().Title(title).EchoMode(huh.EchoModePassword).Value(&answer).
		Validate(func(value string) error {
			if strings.TrimSpace(value) == "" {
				return fmt.Errorf("Enter a value to continue.")
			}
			return nil
		})))
	return strings.TrimSpace(answer), err
}

func (w wizard) databaseSession(ctx context.Context) (*supabase.Client, string, error) {
	var client *supabase.Client
	if token := strings.TrimSpace(os.Getenv(supabase.AccessTokenEnv)); token != "" {
		client = supabase.New(token)
	}
	for {
		options := []huh.Option[string]{
			huh.NewOption("Sign in with Supabase", signInOption),
			huh.NewOption("Use a personal access token", tokenOption),
		}
		if client != nil {
			email, err := client.Account(ctx)
			if err == nil {
				w.ui.Success(fmt.Sprintf("Supabase signed in as %q", email))
				return client, email, nil
			}
			if ctx.Err() != nil {
				return nil, "", ctx.Err()
			}
			w.ui.Failure(err.Error())
			options = append(options, huh.NewOption("Retry current credential", retryOption))
		}

		options = append(options, huh.NewOption("Cancel", keepOption))
		choice, err := w.selectOne(ctx, "Supabase sign-in", options)
		if err != nil {
			return nil, "", err
		}
		switch choice {
		case keepOption:
			return nil, "", errCancelled
		case signInOption:
			w.ui.Step("Finish signing in through your browser, then return here.")
			client, err = supabase.BrowserSession(ctx, w.input, w.output)
			if err != nil {
				if ctx.Err() != nil {
					return nil, "", ctx.Err()
				}
				w.ui.Failure(err.Error())
			}
		case tokenOption:
			w.ui.Row("Supabase personal access tokens", supabase.PersonalAccessTokensURL)
			w.ui.Step("Use an account token with access to the organization where you want to create a project.")
			token, err := w.secret(ctx, "Supabase personal access token")
			if err != nil {
				return nil, "", err
			}
			client = supabase.New(token)
		}
	}
}

func (w wizard) databaseTarget(ctx context.Context, plan *initproject.Plan, setup *initproject.Setup) error {
	w.ui.Section("Connect Supabase")
	client, email, err := w.databaseSession(ctx)
	if err != nil {
		return err
	}
	organizations, err := client.Organizations(ctx)
	if err != nil {
		return err
	}
	var options []huh.Option[string]
	for _, organization := range organizations {
		if organization.Slug != "" {
			options = append(options, huh.NewOption(fmt.Sprintf("%q (%q)", organization.Name, organization.Slug), organization.Slug))
		}
	}
	organization, err := w.selectOne(ctx, "Supabase organization", options)
	if err != nil {
		return err
	}
	mode, err := w.setupMode(ctx, "Supabase setup")
	if err != nil || mode == "" {
		return err
	}
	regions, err := client.Regions(ctx, organization)
	if err != nil {
		return err
	}
	options = nil
	for _, region := range regions {
		if region.Code != "" {
			options = append(options, huh.NewOption(fmt.Sprintf("%q (%q)", region.Name, region.Code), region.Code))
		}
	}
	region, err := w.selectOne(ctx, "Supabase region", options)
	if err != nil {
		return err
	}
	setup.Database, plan.DatabaseAccount = client, email
	plan.Organization, plan.Region, plan.DatabaseSetup = organization, region, mode
	return nil
}

func (w wizard) hostingSession(ctx context.Context) (*vercel.Session, string, error) {
	session, err := vercel.OpenSession(ctx, strings.TrimSpace(os.Getenv(vercel.TokenEnv)))
	if err != nil {
		return nil, "", err
	}
	for {
		username, err := session.Account(ctx)
		if err == nil {
			w.ui.Success(fmt.Sprintf("Vercel signed in as %q", username))
			return session, username, nil
		}
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		if !errors.Is(err, vercel.ErrSignInRequired) {
			w.ui.Failure(err.Error())
		}
		choice, err := w.selectOne(ctx, "Vercel sign-in", []huh.Option[string]{
			huh.NewOption("Sign in with Vercel", signInOption),
			huh.NewOption("Check again", retryOption),
			huh.NewOption("Cancel", keepOption),
		})
		if err != nil {
			return nil, "", err
		}
		switch choice {
		case keepOption:
			return nil, "", errCancelled
		case signInOption:
			if err := session.Login(ctx, w.input, w.output); err != nil {
				w.ui.Failure(err.Error())
			}
		}
	}
}

func (w wizard) hostingTarget(ctx context.Context, plan *initproject.Plan, setup *initproject.Setup) error {
	w.ui.Section("Connect Vercel")
	session, username, err := w.hostingSession(ctx)
	if err != nil {
		return err
	}
	teams, err := session.Teams(ctx)
	if err != nil {
		return err
	}
	var options []huh.Option[string]
	for _, team := range teams {
		options = append(options, huh.NewOption(fmt.Sprintf("%q (%q)", team.Name, team.Slug), team.ID))
	}
	team, err := w.selectOne(ctx, "Vercel team", options)
	if err != nil {
		return err
	}
	mode, err := w.setupMode(ctx, "Vercel setup")
	if err != nil || mode == "" {
		return err
	}
	if mode == initproject.ConfigureNow {
		deployment, err := w.selectOne(ctx, "First Vercel deployment", []huh.Option[string]{
			huh.NewOption("Deploy to Production", deployNow),
			huh.NewOption("Skip for now", skipDeployment),
		})
		if err != nil {
			return err
		}
		plan.DeployNow = deployment == deployNow
	}
	setup.Hosting, plan.HostingAccount = session, username
	plan.Team, plan.HostingSetup = team, mode
	return nil
}

func (w wizard) resumeAccounts(ctx context.Context, state *initproject.State, setup *initproject.Setup) error {
	w.ui.Section("Resume project setup")
	w.ui.Row("Project", state.Destination())
	if state.Organization != "" && (state.CleanupStarted || !state.DatabaseReady) && (!state.CleanupStarted || state.DatabaseRef != "") {
		client, email, err := w.databaseSession(ctx)
		if err != nil {
			return err
		}
		if email != state.DatabaseAccount {
			return fmt.Errorf("use the Supabase account originally selected for this project")
		}
		setup.Database = client
	}
	if state.Team != "" && (!state.CleanupStarted || state.HostingProject != "") {
		session, username, err := w.hostingSession(ctx)
		if err != nil {
			return err
		}
		if username != state.HostingAccount {
			return fmt.Errorf("use the Vercel account originally selected for this project")
		}
		setup.Hosting = session
	}
	return nil
}
