package initapp

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jmurrah/crake/internal/cli/internal/terminal"
	"github.com/jmurrah/crake/internal/integrations/supabase"
	supabasescaffold "github.com/jmurrah/crake/internal/scaffold/providers/supabase"
)

type initPrompt struct {
	terminal *os.File
	reader   *bufio.Reader
	output   io.Writer
}

func (p *initPrompt) read(question string) (string, error) {
	terminal.New(p.output).Prompt(question)
	answer, err := p.reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read answer: %w", err)
	}
	return strings.TrimSpace(answer), nil
}

func (p *initPrompt) confirm(question string) (bool, error) {
	answer, err := p.read(question + " [y/N] ")
	return strings.EqualFold(answer, "y") || strings.EqualFold(answer, "yes"), err
}

func initPreflight(ctx context.Context, name string, resume bool, prompt *initPrompt, output io.Writer) error {
	ui := terminal.New(output)
	ui.Section("Connect services")
	token := os.Getenv(supabase.AccessTokenEnv)
	if strings.TrimSpace(token) != "" {
		email, err := supabase.New(token).Account(ctx)
		if err != nil {
			return fmt.Errorf("verify Supabase Management API sign-in: %w", err)
		}
		ui.Success(fmt.Sprintf("Supabase Management API account %q", email))
	} else {
		email, err := savedAccount(ctx, prompt)
		if err != nil {
			return err
		}
		ui.Success(fmt.Sprintf("Supabase CLI signed in as %q", email))
		return fmt.Errorf("set %s to authorize Crake's Management API provisioning", supabase.AccessTokenEnv)
	}
	ui.Blank()
	ui.Section("Check capabilities")
	if err := supabasescaffold.CheckSettings(os.Getenv, resume); err != nil {
		return err
	}
	ui.Success("Required Supabase provisioning settings present")
	if resume {
		return nil
	}

	ui.Blank()
	ui.Row("Organization", fmt.Sprintf("%q", os.Getenv(supabase.OrgEnv)))
	ui.Row("Region", fmt.Sprintf("%q", os.Getenv(supabase.RegionEnv)))
	ui.Line("  Additional infrastructure cost depends on the selected organization's plan.")
	if prompt == nil || name == "" {
		return nil
	}
	yes, err := prompt.confirm(fmt.Sprintf("Create project %q and provision Supabase?", name))
	if err != nil {
		return err
	}
	if !yes {
		return errors.New("project creation cancelled")
	}
	return nil
}

func savedAccount(ctx context.Context, prompt *initPrompt) (string, error) {
	email, err := supabase.SavedAccount(ctx)
	if !errors.Is(err, supabase.ErrSignInRequired) || prompt == nil {
		return email, err
	}
	yes, err := prompt.confirm("Sign in with the Supabase CLI?")
	if err != nil {
		return "", err
	}
	if !yes {
		return "", supabase.ErrSignInRequired
	}
	if err := supabase.Login(ctx, prompt.terminal, prompt.output); err != nil {
		return "", err
	}
	return supabase.SavedAccount(ctx)
}
