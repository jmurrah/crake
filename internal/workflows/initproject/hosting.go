package initproject

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmurrah/crake/internal/integrations"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	supabaseapp "github.com/jmurrah/crake/internal/scaffold/providers/supabase"
)

func (s *State) setupHosting(ctx context.Context, setup Setup) error {
	if err := setup.stage(HostingStage, func() error {
		if err := s.createHosting(ctx, setup); err != nil {
			return err
		}
		if !s.DeployNow {
			return setup.Hosting.VerifyProject(ctx, s.target())
		}
		return nil
	}); err != nil {
		return err
	}
	if !s.DeployNow {
		return nil
	}
	if err := setup.stage(DeploymentStage, func() error { return s.deployHosting(ctx, setup) }); err != nil {
		return fmt.Errorf("%w: %w", ErrDeployment, err)
	}
	return nil
}

var ErrDeployment = errors.New("Production deployment incomplete")

func (s *State) DeferDeployment() error {
	s.DeployNow = false
	if err := s.save(); err != nil {
		s.DeployNow = true
		return err
	}
	return nil
}

func (s *State) createHosting(ctx context.Context, setup Setup) error {
	hosting := setup.Hosting
	if s.HostingProject == "" {
		exists, err := hosting.ProjectNamed(ctx, s.Team, s.Name)
		if err != nil {
			return err
		}
		if s.PendingCreate == pendingHosting {
			return &UnresolvedCreate{Provider: pendingHosting, Owner: s.Team, Name: s.Name, Exists: exists}
		}
		if exists {
			return fmt.Errorf("Vercel project %q already exists in %s", s.Name, s.Team)
		}
		var databaseURL, key string
		if s.Organization != "" {
			var err error
			databaseURL, key, err = supabaseapp.ReadPublicConfig(s.destination, s.DatabaseRef)
			if err != nil {
				return err
			}
		}
		s.PendingCreate = pendingHosting
		if err := s.save(); err != nil {
			s.PendingCreate = ""
			return err
		}
		project, err := hosting.CreateProject(ctx, s.Team, s.Name, databaseURL, key)
		if err != nil {
			var rejected *integrations.CreateRejected
			if errors.As(err, &rejected) {
				s.PendingCreate = ""
				return errors.Join(err, s.save())
			}
			return err
		}
		s.HostingProject, s.PendingCreate = project, ""
		if err := s.save(); err != nil {
			return fmt.Errorf("record Vercel project %s: %w", project, err)
		}
	}
	return nil
}

func (s *State) deployHosting(ctx context.Context, setup Setup) error {
	hosting := setup.Hosting
	if s.DeploymentURL != "" {
		return nil
	}
	submitted := false
	if s.DeploymentAttempt == "" {
		if err := hosting.VerifyProject(ctx, s.target()); err != nil {
			return err
		}
		s.DeploymentAttempt = newAttemptID()
		if err := s.save(); err != nil {
			s.DeploymentAttempt = ""
			return err
		}
		if err := hosting.SubmitProduction(ctx, s.destination, s.target(), s.DeploymentAttempt); err != nil {
			if errors.Is(err, vercel.ErrSubmissionNotStarted) {
				s.DeploymentAttempt = ""
				return errors.Join(err, s.save())
			}
			return err
		}
		submitted = true
	}
	result, err := hosting.WaitProduction(ctx, s.target(), s.DeploymentAttempt, submitted)
	if result.Failed {
		s.DeploymentAttempt = ""
		return errors.Join(err, s.save())
	}
	if err != nil {
		return err
	}
	s.DeploymentURL = result.URL
	return nil
}
