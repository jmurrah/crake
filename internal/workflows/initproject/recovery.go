package initproject

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmurrah/crake/internal/integrations/vercel"
)

// AuthorizeDeploymentRetry rechecks scoped inventory before clearing an absent attempt.
func (s *State) AuthorizeDeploymentRetry(ctx context.Context, hosting *vercel.Session, failure *vercel.UnresolvedDeployment) error {
	if hosting == nil || failure.Attempt != s.DeploymentAttempt {
		return fmt.Errorf("deployment reconciliation does not match the recorded attempt")
	}
	if err := hosting.ConfirmAttemptAbsent(ctx, s.target(), s.DeploymentAttempt); err != nil {
		return err
	}
	s.DeploymentAttempt = ""
	return s.save()
}

// UnresolvedCreate reports a fresh inventory check for an unconfirmed create.
type UnresolvedCreate struct {
	Provider, Owner, Name string
	Exists                bool
}

func (e *UnresolvedCreate) Error() string {
	if e.Exists {
		return fmt.Sprintf("%s now lists %q in %s, but the create attempt did not confirm ownership; check the provider dashboard and resolve it manually before retrying", e.Provider, e.Name, e.Owner)
	}
	return fmt.Sprintf("%s does not list %q in %s yet; confirm the outcome in the provider dashboard before sending another create request", e.Provider, e.Name, e.Owner)
}

// AuthorizeCreateRetry clears an unresolved attempt after the operator confirms no project was created.
func (s *State) AuthorizeCreateRetry(failure *UnresolvedCreate) error {
	if failure.Exists || failure.Provider != s.PendingCreate {
		return failure
	}
	s.PendingCreate = ""
	if err := s.save(); err != nil {
		s.PendingCreate = failure.Provider
		return err
	}
	return nil
}

func (s *State) finish() error {
	if !s.Started() {
		return nil
	}
	// Keep the ownership marker intact while the recovery record exists.
	if err := os.Remove(s.receipt); err != nil {
		return err
	}
	owned := s.ownsApp()
	s.ID = ""
	if owned {
		if err := os.Remove(filepath.Join(s.destination, ownerFile)); err != nil {
			return fmt.Errorf("cloud setup record closed; remove the leftover %s marker manually: %w", ownerFile, err)
		}
	}
	return nil
}
