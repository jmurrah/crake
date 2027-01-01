package supabase

import (
	"context"
	_ "embed"
	"fmt"
	"path/filepath"

	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/scaffold"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
)

//go:embed templates/browser.tmpl
var browserClient string

func WriteClient(destination string, config nextjs.Config) error {
	path := filepath.Join("lib", "supabase", "browser"+config.Extension())
	if config.SourceDirectory {
		path = filepath.Join("src", path)
	}
	return scaffold.WriteStarterFile(destination, path, browserClient)
}

func ConnectApp(ctx context.Context, client *supabaseapi.Client, destination, ref string) error {
	if err := client.WaitReady(ctx, ref); err != nil {
		return err
	}
	key, err := client.PublishableKey(ctx, ref)
	if err != nil {
		return err
	}
	env := fmt.Sprintf("%s=%s\n%s=%s\n", appSupabaseURL, supabaseapi.ProjectURL(ref), appSupabaseKey, key)
	return scaffold.WriteStarterFile(destination, localEnvFile, env)
}
