package initapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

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
		if err := settingInput(ctx, w, differentNamePrompt, &plan.Name, false, true, func(name string) error {
			return validateName(root, name, setup.Hosting != nil)
		}); err != nil {
			return "", "", err
		}
	}
}
