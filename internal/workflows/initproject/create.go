package initproject

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmurrah/crake/internal/connections"
	"github.com/jmurrah/crake/internal/integrations"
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
}

func (s *State) Run(ctx context.Context, setup Setup) error {
	if s.CleanupStarted {
		return fmt.Errorf("cleanup is in progress")
	}
	if err := s.scaffold(ctx, setup); err != nil {
		return err
	}
	bindings := make(map[string]connections.ProjectTarget)
	resources := make(map[string]connections.ProjectTarget)
	if s.Organization != "" {
		if err := s.setupDatabase(ctx, setup); err != nil {
			return err
		}
		target := connections.ProjectTarget{Provider: "supabase", Account: s.Organization, ProjectID: s.DatabaseRef}
		if s.ConfiguresDatabase() {
			bindings["database"] = target
		} else {
			resources["database"] = target
		}
	}
	if s.Team != "" {
		if err := s.setupHosting(ctx, setup); err != nil {
			return err
		}
		target := connections.ProjectTarget{Provider: "vercel", Account: s.Team, ProjectID: s.HostingProject}
		if s.ConfiguresHosting() {
			bindings["hosting"] = target
		} else {
			resources["hosting"] = target
		}
	}
	if len(bindings)+len(resources) != 0 {
		if err := connections.WriteNew(s.destination, s.Name, bindings, resources); err != nil {
			return err
		}
	}
	if err := os.Remove(s.receipt); err != nil {
		return err
	}
	// The ownership marker is only needed while a receipt can be resumed.
	if err := os.Remove(filepath.Join(s.destination, ownerFile)); err != nil {
		setup.Progress(fmt.Sprintf("Setup complete. Remove the temporary ownership marker at %s", filepath.Join(s.destination, ownerFile)))
	}
	return nil
}

func (s *State) scaffold(ctx context.Context, setup Setup) error {
	if s.HasPartialApp() {
		return fmt.Errorf("the initializer left a partial app at %s", s.destination)
	}
	if s.hasMarker(s.ID + "\n") {
		if err := scaffold.RequireNodeApp(s.destination); err != nil {
			return err
		}
		if !s.AppCreated {
			s.AppCreated = true
			return s.save()
		}
		return nil
	}
	if s.AppCreated {
		return fmt.Errorf("generated app ownership could not be verified at %s", s.destination)
	}
	if _, err := nextjs.CreateTracked(ctx, setup.Root, s.Name, setup.Install, func(destination string) error {
		return scaffold.WriteStarterFile(destination, ownerFile, s.partialMarker())
	}); err != nil {
		return err
	}
	if err := scaffold.WriteStarterFile(s.destination, ownerFile, s.ID+"\n"); err != nil {
		return err
	}
	s.AppCreated = true
	return s.save()
}

func (s *State) setupDatabase(ctx context.Context, setup Setup) error {
	client := setup.Database
	if s.DatabaseRef == "" {
		exists, err := client.ProjectNamed(ctx, s.Organization, s.Name)
		if err != nil {
			return err
		}
		if s.DatabasePending {
			return &UnresolvedCreate{Provider: "Supabase", Owner: s.Organization, Name: s.Name, Exists: exists}
		}
		if exists {
			return fmt.Errorf("Supabase project %q already exists in %s", s.Name, s.Organization)
		}
		setup.Progress("Creating Supabase project")
		s.DatabasePending = true
		if err := s.save(); err != nil {
			s.DatabasePending = false
			return err
		}
		password := setup.DatabasePassword
		if password == "" {
			password = "Cr1!" + rand.Text()
		}
		ref, err := client.Create(ctx, s.Name, s.Organization, s.Region, password)
		if err != nil {
			var rejected *integrations.CreateRejected
			if errors.As(err, &rejected) {
				s.DatabasePending = false
				return errors.Join(err, s.save())
			}
			return err
		}
		s.DatabaseRef, s.DatabasePending = ref, false
		if err := s.save(); err != nil {
			return fmt.Errorf("record Supabase project %s: %w", ref, err)
		}
	}
	configure := s.ConfiguresDatabase()
	if configure {
		if err := supabaseapp.RecordProjectRef(s.destination, s.DatabaseRef); err != nil {
			return err
		}
		if s.DatabaseReady {
			return nil
		}
	}
	if _, err := client.ProjectStatus(ctx, s.DatabaseRef, s.Organization); err != nil {
		return err
	}
	if !configure {
		return nil
	}
	setup.Progress("Configuring and verifying the Supabase database")
	if err := supabaseapp.Connect(ctx, client, s.destination, s.DatabaseRef); err != nil {
		return err
	}
	s.DatabaseReady = true
	return s.save()
}

func (s *State) setupHosting(ctx context.Context, setup Setup) error {
	hosting := setup.Hosting
	if s.HostingProject == "" {
		exists, err := hosting.ProjectNamed(ctx, s.Team, s.Name)
		if err != nil {
			return err
		}
		if s.HostingPending {
			return &UnresolvedCreate{Provider: "Vercel", Owner: s.Team, Name: s.Name, Exists: exists}
		}
		if exists {
			return fmt.Errorf("Vercel project %q already exists in %s", s.Name, s.Team)
		}
		var databaseURL, key string
		if s.ConfiguresDatabase() && s.ConfiguresHosting() {
			var err error
			databaseURL, key, err = supabaseapp.ReadPublicConfig(s.destination, s.DatabaseRef)
			if err != nil {
				return err
			}
		}
		setup.Progress("Creating Vercel project")
		s.HostingPending = true
		if err := s.save(); err != nil {
			s.HostingPending = false
			return err
		}
		project, err := hosting.CreateProject(ctx, s.Team, s.Name, databaseURL, key)
		if err != nil {
			var rejected *integrations.CreateRejected
			if errors.As(err, &rejected) {
				s.HostingPending = false
				return errors.Join(err, s.save())
			}
			return err
		}
		s.HostingProject, s.HostingPending = project, false
		if err := s.save(); err != nil {
			return fmt.Errorf("record Vercel project %s: %w", project, err)
		}
	}
	if !s.DeploysHosting() {
		return hosting.VerifyProject(ctx, s.target())
	}
	if s.DeploymentURL != "" {
		return nil
	}
	if s.DeploymentAttempt == "" {
		if err := hosting.VerifyProject(ctx, s.target()); err != nil {
			return err
		}
		s.DeploymentAttempt = newAttemptID()
		if err := s.save(); err != nil {
			s.DeploymentAttempt = ""
			return err
		}
		setup.Progress("Submitting the first Vercel Production deployment")
		if err := hosting.SubmitProduction(ctx, s.destination, s.target(), s.DeploymentAttempt); err != nil {
			return err
		}
	}
	setup.Progress("Waiting for the recorded Vercel Production deployment")
	result, err := hosting.WaitProduction(ctx, s.target(), s.DeploymentAttempt)
	if result.Failed {
		s.DeploymentAttempt = ""
		return errors.Join(err, s.save())
	}
	if err != nil {
		return err
	}
	if s.ConfiguresDatabase() {
		if err := vercel.New("").VerifyProductionSmoke(ctx, result.URL, os.Getenv(vercel.BypassEnv)); err != nil {
			return err
		}
	}
	s.DeploymentURL = result.URL
	return s.save()
}

// UnresolvedCreate reports a fresh inventory check for an unconfirmed create.
type UnresolvedCreate struct {
	Provider, Owner, Name string
	Exists                bool
}

func (e *UnresolvedCreate) Error() string {
	if e.Exists {
		return fmt.Sprintf("%s now lists %q in %s, but the create attempt did not confirm ownership; reconcile it in the provider dashboard", e.Provider, e.Name, e.Owner)
	}
	return fmt.Sprintf("%s does not list %q in %s yet; confirm the outcome in the provider dashboard before sending another create request", e.Provider, e.Name, e.Owner)
}

// AuthorizeCreateRetry clears an unresolved attempt after the operator confirms no project was created.
func (s *State) AuthorizeCreateRetry(failure *UnresolvedCreate) error {
	if failure.Exists {
		return failure
	}
	if failure.Provider == "Supabase" {
		s.DatabasePending = false
	} else {
		s.HostingPending = false
	}
	return s.save()
}
