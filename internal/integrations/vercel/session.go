package vercel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/jmurrah/crake/internal/integrations"
)

const (
	productionTarget = "production"
	teamsAPI         = "/v2/teams"
	projectsAPI      = "/v9/projects"
	projectListAPI   = "/v10/projects"
	projectCreateAPI = "/v11/projects"
)

// Session uses supported Vercel CLI authentication without reading its credential store.
type Session struct {
	path  string
	token string
}

func OpenSession(ctx context.Context, token string) (*Session, error) {
	path, err := FindCLI(ctx)
	if err != nil {
		return nil, err
	}
	probe, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	out, err := cliCommand(probe, path, "api", "--help").Output()
	if probe.Err() != nil {
		return nil, probe.Err()
	}
	if err != nil || !strings.Contains(string(out), "--confirm-name") {
		return nil, fmt.Errorf("managed Vercel CLI does not support authenticated API requests with cleanup confirmation")
	}
	return &Session{path: path, token: token}, nil
}

func (s *Session) Login(ctx context.Context, input *os.File, output io.Writer) error {
	command := cliCommand(ctx, s.path, "login")
	command.Env = slices.DeleteFunc(command.Env, func(entry string) bool {
		return strings.HasPrefix(strings.ToUpper(entry), "CI=")
	})
	command.Stdin, command.Stdout, command.Stderr = input, output, output
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("Vercel sign-in did not complete")
	}
	s.token = ""
	return nil
}

// ErrSignInRequired means the selected Vercel credential cannot authenticate.
var ErrSignInRequired = errors.New("Vercel sign-in required")

func (s *Session) Account(ctx context.Context) (string, error) {
	var result struct {
		User struct{ Username string }
	}
	if err := s.api(ctx, "/v2/user", "", &result); err != nil {
		if failure, ok := err.(*apiFailure); ok {
			switch failure.code {
			case "login_required", "not_authorized", "unauthorized":
				return "", ErrSignInRequired
			}
		}
		return "", err
	}
	if result.User.Username == "" {
		return "", fmt.Errorf("Vercel response is missing the signed-in username")
	}
	return result.User.Username, nil
}

type Team struct {
	ID, Slug, Name string
}

func (s *Session) Teams(ctx context.Context) ([]Team, error) {
	var teams []Team
	var cursor int64
	for {
		var page struct {
			Teams      []Team
			Pagination struct{ Next int64 }
		}
		path := teamsAPI
		if cursor != 0 {
			path += "?until=" + strconv.FormatInt(cursor, 10)
		}
		if err := s.api(ctx, path, "", &page); err != nil {
			return nil, err
		}
		for _, team := range page.Teams {
			if teamID.MatchString(team.ID) {
				teams = append(teams, team)
			}
		}
		if page.Pagination.Next == 0 {
			return teams, nil
		}
		if cursor != 0 && page.Pagination.Next >= cursor {
			return nil, fmt.Errorf("Vercel team pagination did not advance")
		}
		cursor = page.Pagination.Next
	}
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

type apiFailure struct{ code string }

func (e *apiFailure) Error() string {
	if e.code == "" {
		return "Vercel CLI could not confirm the API request"
	}
	return "Vercel API error: " + e.code
}

func (s *Session) api(ctx context.Context, endpoint, scope string, result any, options ...string) error {
	return s.apiInput(ctx, endpoint, scope, result, "", options...)
}

func (s *Session) apiInput(ctx context.Context, endpoint, scope string, result any, input string, options ...string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	args := append([]string{"api", endpoint, "--raw", "--no-retry"}, options...)
	if scope != "" {
		args = append(args, "--scope", scope)
	}
	cmd := cliCommand(ctx, s.path, args...)
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	if s.token != "" {
		cmd.Env = append(cmd.Env, TokenEnv+"="+s.token)
	}
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var envelope struct {
		Status, Reason string
		Error          struct{ Code string }
	}
	if json.Unmarshal(out, &envelope) == nil {
		code := envelope.Error.Code
		if envelope.Status == "error" {
			code = envelope.Reason
		}
		if apiErrorCode.MatchString(code) {
			return &apiFailure{code: code}
		}
	}
	if err != nil {
		return &apiFailure{}
	}
	if result != nil && json.Unmarshal(out, result) != nil {
		return fmt.Errorf("Vercel CLI returned an invalid API response")
	}
	return nil
}
