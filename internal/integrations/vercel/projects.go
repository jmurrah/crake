package vercel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/jmurrah/crake/internal/integrations"
)

// ProjectDashboardURL opens the project in the selected team's dashboard.
func ProjectDashboardURL(teamSlug, name string) string {
	if teamSlug == "" || name == "" {
		return ""
	}
	return "https://vercel.com/" + url.PathEscape(teamSlug) + "/" + url.PathEscape(name)
}

type project struct {
	ID, Name, AccountID string
}

type projectPage struct {
	Projects   []project
	Pagination struct{ Next int64 }
}

func (p *projectPage) UnmarshalJSON(data []byte) error {
	// The project listing API can return either a collection or a bare array.
	if len(data) != 0 && data[0] == '[' {
		return json.Unmarshal(data, &p.Projects)
	}
	type collection projectPage
	return json.Unmarshal(data, (*collection)(p))
}

func ValidateProjectName(name string) error {
	if !projectName.MatchString(name) {
		return fmt.Errorf("Vercel project names must use lowercase letters, digits, and hyphens and contain at most 100 characters")
	}
	return nil
}

func (s *Session) ProjectNamed(ctx context.Context, team, name string) (bool, error) {
	if !teamID.MatchString(team) || !projectName.MatchString(name) {
		return false, fmt.Errorf("invalid Vercel team or project name; use at most 100 characters")
	}
	// Search first. If the result is paginated, traverse the entire team inventory.
	path := projectListAPI + "?search=" + name
	searched := true
	var cursor int64
	for {
		var page projectPage
		if err := s.api(ctx, path, team, &page); err != nil {
			return false, err
		}
		if page.Projects == nil {
			return false, fmt.Errorf("Vercel response is missing project inventory")
		}
		for _, project := range page.Projects {
			if project.Name == name {
				if project.AccountID != team || !projectID.MatchString(project.ID) {
					return false, fmt.Errorf("Vercel inventory returned a project outside the selected team")
				}
				return true, nil
			}
		}
		if page.Pagination.Next == 0 {
			return false, nil
		}
		if searched {
			path, searched = projectListAPI, false
			continue
		}
		if cursor != 0 && page.Pagination.Next >= cursor {
			return false, fmt.Errorf("Vercel project pagination did not advance")
		}
		cursor = page.Pagination.Next
		path = projectListAPI + "?until=" + strconv.FormatInt(cursor, 10)
	}
}

type productionEnv struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Target string `json:"target"`
	Type   string `json:"type"`
}

func (s *Session) CreateProject(ctx context.Context, team, name, databaseURL, publishableKey string) (string, error) {
	if !teamID.MatchString(team) || !projectName.MatchString(name) {
		return "", fmt.Errorf("invalid Vercel team or project name")
	}
	body := struct {
		Name                 string          `json:"name"`
		Framework            string          `json:"framework"`
		EnvironmentVariables []productionEnv `json:"environmentVariables,omitempty"`
	}{Name: name, Framework: "nextjs"}
	if databaseURL != "" {
		body.EnvironmentVariables = []productionEnv{
			{Key: "NEXT_PUBLIC_SUPABASE_URL", Value: databaseURL, Target: productionTarget, Type: "plain"},
			{Key: "NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY", Value: publishableKey, Target: productionTarget, Type: "plain"},
		}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	var result project
	err = s.apiInput(ctx, projectCreateAPI+"?teamId="+team, "", &result, string(payload), "-X", "POST", "--input", "-")
	if failure, ok := err.(*apiFailure); ok {
		switch failure.code {
		case "bad_request", "forbidden", "unauthorized", "not_authorized", "login_required", "conflict", "project_already_exists", "invalid_project_name":
			return "", &integrations.CreateRejected{Cause: err}
		}
	}
	if err != nil {
		return "", err
	}
	if !projectID.MatchString(result.ID) || result.AccountID != team || result.Name != name {
		return "", fmt.Errorf("Vercel create response did not confirm the requested project identity")
	}
	return result.ID, nil
}

func (s *Session) VerifyProject(ctx context.Context, target Target) error {
	if !target.Valid() {
		return fmt.Errorf("invalid Vercel team or project ID")
	}
	var result project
	if err := s.api(ctx, projectsAPI+"/"+target.Project+"?teamId="+target.Team, "", &result); err != nil {
		if failure, ok := err.(*apiFailure); ok {
			switch failure.code {
			case "login_required", "unauthorized", "not_authorized":
				return ErrSignInRequired
			case "forbidden":
				return &integrations.AccessDenied{Provider: "Vercel", Operation: "read project", Status: 403}
			}
		}
		return err
	}
	if result.ID != target.Project || result.AccountID != target.Team {
		return fmt.Errorf("Vercel project identity did not match the selected team")
	}
	return nil
}

func (s *Session) DeleteProject(ctx context.Context, target Target) error {
	if !target.Valid() {
		return fmt.Errorf("invalid Vercel cleanup target")
	}
	var result projectPage
	if err := s.api(ctx, projectListAPI+"?ids="+target.Project, target.Team, &result); err != nil {
		return err
	}
	if result.Projects == nil {
		return fmt.Errorf("Vercel response is missing cleanup project inventory")
	}
	if len(result.Projects) == 0 {
		return nil
	}
	if len(result.Projects) != 1 || result.Projects[0].ID != target.Project || result.Projects[0].AccountID != target.Team {
		return fmt.Errorf("Vercel cleanup target identity did not match the selected team")
	}
	path := projectsAPI + "/" + target.Project
	return s.api(ctx, path+"?teamId="+target.Team, "", nil, "-X", "DELETE", "--confirm-name", path)
}
