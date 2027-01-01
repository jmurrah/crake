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

func (w wizard) databaseSession(ctx context.Context) (*supabase.Client, error) {
	var client *supabase.Client
	if token := strings.TrimSpace(os.Getenv(supabase.AccessTokenEnv)); token != "" {
		client = supabase.New(token)
	}
	for {
		options := []huh.Option[string]{
			huh.NewOption("Sign in with your browser", signInOption),
			huh.NewOption("Use a personal access token", tokenOption),
		}
		if client != nil {
			_, err := client.Account(ctx)
			if err == nil {
				w.ui.Blank()
				w.ui.Success("Supabase connected")
				w.ui.Blank()
				return client, nil
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			w.ui.Failure(err.Error())
			options = append(options, huh.NewOption("Retry this access token", retryOption))
		}

		options = append(options, huh.NewOption("Cancel setup", keepOption))
		choice := signInOption
		err := settingSelect(ctx, w, "Supabase sign-in", &choice, true, options...)
		if err != nil {
			return nil, err
		}
		switch choice {
		case keepOption:
			return nil, errCancelled
		case signInOption:
			w.cursor.restore()
			w.ui.Blank()
			client, err = supabase.BrowserSession(ctx, w.input, w.output)
			if err != nil {
				if ctx.Err() != nil {
					return nil, ctx.Err()
				}
				w.ui.Failure(err.Error())
			}
		case tokenOption:
			w.ui.Row("Supabase personal access tokens", supabase.PersonalAccessTokensURL)
			w.ui.Step("Use an account token with access to the organization where you want to create a project.")
			token, err := w.accessToken(ctx, "Supabase personal access token")
			if errors.Is(err, errBack) {
				continue
			}
			if err != nil {
				return nil, err
			}
			client = supabase.New(token)
		}
	}
}

func (w wizard) accessToken(ctx context.Context, title string) (string, error) {
	var token string
	err := settingInput(ctx, w, title, &token, true, true, func(value string) error {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("enter an access token")
		}
		return nil
	})
	return strings.TrimSpace(token), err
}

func (w wizard) hostingSession(ctx context.Context) (*vercel.Session, error) {
	session, err := vercel.OpenSession(ctx, strings.TrimSpace(os.Getenv(vercel.TokenEnv)))
	if err != nil {
		return nil, err
	}
	for {
		_, err := session.Account(ctx)
		if err == nil {
			w.ui.Blank()
			w.ui.Success("Vercel connected")
			w.ui.Blank()
			return session, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !errors.Is(err, vercel.ErrSignInRequired) {
			w.ui.Failure(err.Error())
		}
		choice := signInOption
		err = settingSelect(ctx, w, "Vercel sign-in", &choice, true,
			huh.NewOption("Sign in with your browser", signInOption),
			huh.NewOption("Use an access token", tokenOption),
			huh.NewOption("Check sign-in again", retryOption),
			huh.NewOption("Cancel setup", keepOption))
		if err != nil {
			return nil, err
		}
		switch choice {
		case keepOption:
			return nil, errCancelled
		case signInOption:
			w.cursor.restore()
			if err := session.Login(ctx, w.input, w.output); err != nil {
				w.ui.Failure(err.Error())
			}
		case tokenOption:
			token, err := w.accessToken(ctx, "Vercel access token")
			if errors.Is(err, errBack) {
				continue
			}
			if err != nil {
				return nil, err
			}
			session, err = vercel.OpenSession(ctx, token)
			if err != nil {
				return nil, err
			}
		}
	}
}

func (w wizard) resumeAccounts(ctx context.Context, state *initproject.State, setup *initproject.Setup) error {
	w.ui.Section("Resume project setup")
	w.ui.Row("Project", state.Destination())
	if state.Organization != "" && (!state.CleanupStarted || state.DatabaseRef != "") {
		client, err := w.databaseSession(ctx)
		if errors.Is(err, errBack) {
			return errCancelled
		}
		if err != nil {
			return err
		}
		setup.Database = client
	}
	if state.Team != "" && (!state.CleanupStarted || state.HostingProject != "") {
		session, err := w.hostingSession(ctx)
		if errors.Is(err, errBack) {
			return errCancelled
		}
		if err != nil {
			return err
		}
		setup.Hosting = session
	}
	return nil
}
