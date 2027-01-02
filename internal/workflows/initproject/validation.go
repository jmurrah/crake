package initproject

import (
	"github.com/jmurrah/crake/internal/integrations"
	"github.com/jmurrah/crake/internal/integrations/supabase"
)

func (s *State) valid() bool {
	if !integrations.ValidAttemptID(s.ID) || (s.Team == "" && s.Organization == "") {
		return false
	}
	if s.DatabaseRef != "" && (s.Organization == "" || !supabase.ValidRef(s.DatabaseRef)) {
		return false
	}
	if s.HostingProject != "" && !s.target().Valid() {
		return false
	}
	if s.DeploymentAttempt != "" && (!integrations.ValidAttemptID(s.DeploymentAttempt) || s.HostingProject == "") {
		return false
	}
	switch s.PendingCreate {
	case pendingDatabase:
		return s.DatabaseRef == "" && s.Organization != "" && s.HostingProject == ""
	case pendingHosting:
		return s.HostingProject == "" && s.Team != "" && (s.Organization == "" || s.DatabaseRef != "" || s.CleanupStarted)
	default:
		return s.PendingCreate == ""
	}
}
