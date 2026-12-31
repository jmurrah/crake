package initproject

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func (s *State) Resources() []string {
	var resources []string
	if s.HostingProject != "" {
		resources = append(resources, fmt.Sprintf("Vercel project %s (%s) and its deployments", s.HostingProject, s.Team))
	}
	if s.DatabaseRef != "" {
		resources = append(resources, fmt.Sprintf("Supabase project %s (%s) and its database", s.DatabaseRef, s.Organization))
	}
	if s.ownsApp() {
		resources = append(resources, fmt.Sprintf("All local files under %s", s.destination))
	}
	return resources
}

// Cleanup removes only explicitly confirmed, recorded resources and records partial progress.
func (s *State) Cleanup(ctx context.Context, setup Setup) error {
	s.CleanupStarted = true
	if err := s.save(); err != nil {
		return err
	}
	if s.HostingProject != "" {
		if err := setup.Hosting.DeleteProject(ctx, s.target()); err != nil {
			return err
		}
		setup.Progress("Vercel project removed or already absent: " + s.HostingProject)
		s.HostingProject, s.DeploymentAttempt, s.DeploymentURL = "", "", ""
		if err := s.save(); err != nil {
			return err
		}
	}
	if s.DatabaseRef != "" {
		if err := setup.Database.DeleteProject(ctx, s.DatabaseRef, s.Organization); err != nil {
			return err
		}
		setup.Progress("Supabase project removed or already absent: " + s.DatabaseRef)
		s.DatabaseRef, s.DatabaseReady = "", false
		if err := s.save(); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.ownsApp() {
		if err := os.RemoveAll(s.destination); err != nil {
			return err
		}
		setup.Progress("Removed local files under " + s.destination)
	} else if _, err := os.Lstat(s.destination); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("local files require manual review at %s; ownership could not be verified", s.destination)
	}
	if s.DatabasePending || s.HostingPending {
		return fmt.Errorf("remote ownership is unresolved; the receipt remains for reconciliation")
	}
	return os.Remove(s.receipt)
}
