package vercel

import (
	"fmt"
	"regexp"

	"github.com/jmurrah/crake/internal/integrations"
)

var (
	projectName    = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,99}$")
	apiErrorCode   = regexp.MustCompile("^[a-z0-9_]{1,64}$")
	teamID         = regexp.MustCompile("^team_[A-Za-z0-9]+$")
	projectID      = regexp.MustCompile("^prj_[A-Za-z0-9]+$")
	deploymentID   = regexp.MustCompile("^dpl_[A-Za-z0-9]+$")
	productionHost = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}\\.vercel\\.app$")
)

func validProductionAttempt(target Target, attempt string) bool {
	return target.Valid() && integrations.ValidAttemptID(attempt)
}

func validProjectNameForTeam(team, name string) bool {
	return teamID.MatchString(team) && projectName.MatchString(name)
}

func ValidateProjectName(name string) error {
	if !projectName.MatchString(name) {
		return fmt.Errorf("Vercel project names must use lowercase letters, digits, and hyphens and contain at most 100 characters")
	}
	return nil
}

func (t Target) Valid() bool {
	return teamID.MatchString(t.Team) && projectID.MatchString(t.Project)
}
