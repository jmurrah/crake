package initproject

import (
	"context"
	"fmt"

	"github.com/jmurrah/crake/internal/connections"
	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	supabaseapp "github.com/jmurrah/crake/internal/scaffold/providers/supabase"
)

type Setup struct {
	Root             string
	Database         *supabaseapi.Client
	DatabasePassword string
	Hosting          *vercel.Session
	Install          nextjs.InstallOutput
	Progress         func(string)
	Stage            func(Stage, func() error) error
}

func (s *State) Run(ctx context.Context, setup Setup) error {
	if s.Organization != "" && setup.Database == nil {
		return fmt.Errorf("Supabase session required for setup")
	}
	if s.Team != "" && setup.Hosting == nil {
		return fmt.Errorf("Vercel session required for setup")
	}
	if s.CleanupStarted {
		return fmt.Errorf("cleanup is in progress")
	}
	if !s.Started() {
		if err := setup.stage(AppStage, func() error { return s.prepareApp(ctx, setup) }); err != nil {
			return err
		}
	} else if !s.ownsApp() {
		return fmt.Errorf("cannot verify the original app at %s", s.destination)
	}
	if err := scaffold.RequireNodeApp(s.destination); err != nil {
		return err
	}
	bindings := make(map[string]connections.Connection)
	if s.Organization != "" {
		if err := s.setupDatabase(ctx, setup); err != nil {
			return err
		}
		target := connections.Connection{Provider: "supabase", Account: s.Organization, ProjectID: s.DatabaseRef}
		bindings["database"] = target
	}
	if s.Team != "" {
		if err := s.setupHosting(ctx, setup); err != nil {
			return err
		}
		target := connections.Connection{Provider: "vercel", Account: s.Team, ProjectID: s.HostingProject}
		bindings["hosting"] = target
	}
	if err := connections.WriteNew(s.destination, s.Name, bindings); err != nil {
		return err
	}
	return s.finish()
}

func (s *State) prepareApp(ctx context.Context, setup Setup) error {
	if _, err := nextjs.Create(ctx, setup.Root, s.Name, s.Next, setup.Install); err != nil {
		return err
	}
	if s.Organization != "" {
		if err := nextjs.InstallPackages(ctx, s.destination, s.Next, setup.Install, "@supabase/supabase-js"); err != nil {
			return err
		}
		if err := supabaseapp.WriteClient(s.destination, s.Next); err != nil {
			return err
		}
	}
	if s.Organization == "" && s.Team == "" {
		return nil
	}
	id := newAttemptID()
	if err := scaffold.WriteStarterFile(s.destination, ownerFile, id+"\n"); err != nil {
		return err
	}
	s.ID = id
	if err := s.save(); err != nil {
		s.ID = ""
		return err
	}
	return nil
}
