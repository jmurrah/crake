package initproject

import (
	"context"
	"fmt"
)

func (s *State) Resources() []string {
	var resources []string
	if s.HostingProject != "" {
		resources = append(resources, fmt.Sprintf("Vercel project %s (%s) and its deployments", s.HostingProject, s.Team))
	}
	if s.DatabaseRef != "" {
		resources = append(resources, fmt.Sprintf("Supabase project %s (%s) and its database", s.DatabaseRef, s.Organization))
	}
	return resources
}

// Cleanup removes only explicitly confirmed, recorded resources and records partial progress.
func (s *State) Cleanup(ctx context.Context, setup Setup) error {
	if s.HostingProject != "" && setup.Hosting == nil {
		return fmt.Errorf("Vercel session required for cleanup")
	}
	if s.DatabaseRef != "" && setup.Database == nil {
		return fmt.Errorf("Supabase session required for cleanup")
	}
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
		s.DatabaseRef = ""
		if err := s.save(); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.PendingCreate != "" {
		return fmt.Errorf("remote ownership is unresolved; reconcile %s in its dashboard before manually removing the setup record at %s", s.PendingCreate, s.receipt)
	}
	return s.finish()
}
