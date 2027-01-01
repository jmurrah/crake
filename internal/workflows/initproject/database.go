package initproject

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/jmurrah/crake/internal/integrations"
	supabaseapp "github.com/jmurrah/crake/internal/scaffold/providers/supabase"
)

func (s *State) setupDatabase(ctx context.Context, setup Setup) error {
	if s.DatabaseRef == "" {
		if err := setup.stage(DatabaseStage, func() error { return s.createDatabase(ctx, setup) }); err != nil {
			return err
		}
	}
	return setup.stage(DatabaseConfigStage, func() error { return s.configureDatabase(ctx, setup) })
}

func (s *State) createDatabase(ctx context.Context, setup Setup) error {
	client := setup.Database
	exists, err := client.ProjectNamed(ctx, s.Organization, s.Name)
	if err != nil {
		return err
	}
	if s.PendingCreate == pendingDatabase {
		return &UnresolvedCreate{Provider: pendingDatabase, Owner: s.Organization, Name: s.Name, Exists: exists}
	}
	if exists {
		return fmt.Errorf("Supabase project %q already exists in %s", s.Name, s.Organization)
	}
	s.PendingCreate = pendingDatabase
	if err := s.save(); err != nil {
		s.PendingCreate = ""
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
			s.PendingCreate = ""
			return errors.Join(err, s.save())
		}
		return err
	}
	s.DatabaseRef, s.PendingCreate = ref, ""
	if err := s.save(); err != nil {
		return fmt.Errorf("record Supabase project %s: %w", ref, err)
	}
	return nil
}

func (s *State) configureDatabase(ctx context.Context, setup Setup) error {
	client := setup.Database
	if _, err := client.ProjectStatus(ctx, s.DatabaseRef, s.Organization); err != nil {
		return err
	}
	return supabaseapp.ConnectApp(ctx, client, s.destination, s.DatabaseRef)
}
