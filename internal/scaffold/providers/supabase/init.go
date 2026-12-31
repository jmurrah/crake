package supabase

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/scaffold"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
)

//go:embed templates/smoke.sql
var smokeSQL string

//go:embed templates/route.ts
var smokeRoute string

// Init creates a scaffold and connects it to a hosted Supabase project.
func Init(ctx context.Context, root, name string, resume bool, recoveryRef string, getenv func(string) string, progress func(string), install nextjs.InstallOutput, preflight func() error) (string, error) {
	var destination, ref string
	var err error
	client := supabaseapi.New(getenv(supabaseapi.AccessTokenEnv))
	if preflight == nil {
		preflight = func() error { return CheckSettings(getenv, resume) }
	}
	if resume {
		destination, _, err = scaffold.Destination(root, name)
		if err != nil {
			return "", err
		}
		ref, err = ReadProjectRef(destination)
		recovering := recoveryRef != "" && errors.Is(err, os.ErrNotExist)
		switch {
		case recovering:
			if !supabaseapi.ValidRef(recoveryRef) {
				return "", fmt.Errorf("invalid Supabase recovery project ref")
			}
			ref = recoveryRef
		case err != nil:
			return "", err
		case recoveryRef != "" && recoveryRef != ref:
			return "", fmt.Errorf("recovery ref differs from the saved Supabase project ref")
		}
		if err := preflight(); err != nil {
			return "", err
		}
		if recovering {
			if err := scaffold.RequireNodeApp(destination); err != nil {
				return "", err
			}
			if err := client.VerifyProject(ctx, ref, name, getenv(supabaseapi.OrgEnv)); err != nil {
				return "", err
			}
			if err := RecordProjectRef(destination, ref); err != nil {
				return "", fmt.Errorf("record recovered Supabase project %s: %w", ref, err)
			}
		}
	} else {
		destination, err = nextjs.Create(ctx, root, name, install, preflight)
		if err != nil {
			return "", err
		}

		if progress != nil {
			progress(fmt.Sprintf("Creating hosted Supabase project in organization %q, region %q", getenv(supabaseapi.OrgEnv), getenv(supabaseapi.RegionEnv)))
		}
		ref, err = client.Create(ctx, name, getenv(supabaseapi.OrgEnv), getenv(supabaseapi.RegionEnv), getenv(supabaseapi.PasswordEnv))
		if err != nil {
			return "", fmt.Errorf("%w (app left at %s); check the Supabase dashboard for the create result before retrying", err, destination)
		}
		if err := RecordProjectRef(destination, ref); err != nil {
			return "", fmt.Errorf("record Supabase project %s in %s: %w; after fixing local storage, rerun crake init %s --resume %s", ref, destination, err, name, ref)
		}
	}

	if progress != nil {
		progress(fmt.Sprintf("Waiting for Supabase project %s", ref))
	}
	if err := Connect(ctx, client, destination, ref); err != nil {
		return "", fmt.Errorf("%w (app left at %s); rerun crake init %s --resume", err, destination, name)
	}
	return destination, nil
}

// CheckSettings checks the environment required for hosted provisioning.
func CheckSettings(getenv func(string) string, resume bool) error {
	names := []string{supabaseapi.AccessTokenEnv}
	if !resume {
		names = append(names, supabaseapi.OrgEnv, supabaseapi.RegionEnv, supabaseapi.PasswordEnv)
	}
	for _, name := range names {
		if strings.TrimSpace(getenv(name)) == "" {
			return fmt.Errorf("set %s before running crake init", name)
		}
	}
	return nil
}

// Connect prepares the starter fixture for a newly provisioned project.
func Connect(ctx context.Context, client *supabaseapi.Client, destination, ref string) error {
	appDir, err := nextjs.AppRouterDir(destination)
	if err != nil {
		return err
	}
	route := filepath.Join(appDir, smokeRoutePath)
	if err := scaffold.CheckStarterFile(destination, route, smokeRoute); err != nil {
		return err
	}
	if err := client.WaitReady(ctx, ref); err != nil {
		return err
	}
	key, err := client.PublishableKey(ctx, ref)
	if err != nil {
		return err
	}
	env := fmt.Sprintf("%s=%s\n%s=%s\n", appSupabaseURL, supabaseapi.ProjectURL(ref), appSupabaseKey, key)
	if err := scaffold.CheckStarterFile(destination, localEnvFile, env); err != nil {
		return err
	}
	version, err := client.MigrationVersion(ctx, ref, smokeMigration)
	if err != nil {
		return err
	}
	migrations, err := os.ReadDir(filepath.Join(destination, migrationsDir))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	suffix := "_" + smokeMigration + ".sql"
	for _, entry := range migrations {
		if !strings.HasSuffix(entry.Name(), suffix) {
			continue
		}
		if version == "" || entry.Name() != version+suffix {
			return fmt.Errorf("existing migration differs from hosted migration history: %s", entry.Name())
		}
		if err := scaffold.CheckStarterFile(destination, filepath.Join(migrationsDir, entry.Name()), smokeSQL); err != nil {
			return err
		}
	}
	if version == "" {
		version, err = client.ApplyMigration(ctx, ref, smokeMigration, smokeSQL)
		if err != nil {
			return err
		}
	}
	if err := scaffold.WriteStarterFile(destination, filepath.Join(migrationsDir, version+suffix), smokeSQL); err != nil {
		return err
	}
	if err := scaffold.WriteStarterFile(destination, route, smokeRoute); err != nil {
		return err
	}
	if err := scaffold.WriteStarterFile(destination, localEnvFile, env); err != nil {
		return err
	}
	return client.WaitForFixture(ctx, ref, key)
}
