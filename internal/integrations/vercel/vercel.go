package vercel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/jmurrah/crake/internal/integrations"
)

type Target struct {
	Team    string
	Project string
}

type Client struct {
	token string
	http  *http.Client
}

func New(token string) *Client {
	return &Client{token: token, http: &http.Client{
		Timeout: requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

func (t Target) Valid() bool {
	return teamID.MatchString(t.Team) && projectID.MatchString(t.Project)
}

type deployment struct {
	ID           string            `json:"uid"`
	URL          string            `json:"url"`
	Project      string            `json:"projectId"`
	Target       string            `json:"target"`
	State        string            `json:"readyState"`
	CustomTarget *struct{}         `json:"customEnvironment"`
	Meta         map[string]string `json:"meta"`
}

// ProjectStatus verifies access to the selected team project.
func (c *Client) ProjectStatus(ctx context.Context, target Target) error {
	if !target.Valid() {
		return fmt.Errorf("invalid Vercel team or project ID")
	}
	query := url.Values{"teamId": {target.Team}}
	var project struct {
		ID        string `json:"id"`
		AccountID string `json:"accountId"`
	}
	if err := c.get(ctx, apiURL+"/v9/projects/"+target.Project+"?"+query.Encode(), "read project", "Authorization", "Bearer "+c.token, &project); err != nil {
		return err
	}
	if project.ID != target.Project || project.AccountID != target.Team {
		return fmt.Errorf("Vercel project identity did not match")
	}
	return nil
}

func (c *Client) CheckBaseline(ctx context.Context, t Target) error {
	results, err := c.list(ctx, t, url.Values{"target": {"production"}, "state": {readyState}, "limit": {"1"}})
	if err != nil {
		return err
	}
	if len(results.Deployments) != 1 {
		return fmt.Errorf("Vercel project %s needs a ready Production baseline before a Preview can be submitted", t.Project)
	}
	d := results.Deployments[0]
	if d.Project != t.Project || d.Target != "production" || d.State != readyState {
		return fmt.Errorf("Vercel did not confirm the selected project's Production baseline")
	}
	return nil
}

type deploymentList struct {
	Deployments []deployment
	Pagination  struct{ Next *int64 }
}

func (c *Client) list(ctx context.Context, target Target, query url.Values) (deploymentList, error) {
	query.Set("teamId", target.Team)
	query.Set("projectId", target.Project)
	var result deploymentList
	err := c.get(ctx, apiURL+deploymentsAPI+"?"+query.Encode(), "list deployments", "Authorization", "Bearer "+c.token, &result)
	return result, err
}

func (c *Client) WaitPreview(ctx context.Context, t Target, attempt, database, savedID string) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		results, err := c.list(ctx, t, url.Values{"meta-" + attemptMeta: {attempt}, "limit": {"2"}})
		if err != nil {
			return "", "", err
		}
		if len(results.Deployments) > 1 || results.Pagination.Next != nil {
			return "", "", fmt.Errorf("multiple Vercel deployments match attempt %s", attempt)
		}
		if len(results.Deployments) == 1 {
			d := results.Deployments[0]
			if !deploymentID.MatchString(d.ID) || (savedID != "" && savedID != d.ID) ||
				d.Project != t.Project || d.Meta[attemptMeta] != attempt || d.Meta[databaseMeta] != database ||
				d.CustomTarget != nil || (d.Target != "" && d.Target != previewTarget) {
				return "", "", fmt.Errorf("Vercel deployment does not match the recorded Preview attempt")
			}
			switch d.State {
			case readyState:
				if !previewHost.MatchString(d.URL) {
					return "", "", fmt.Errorf("Vercel returned an invalid Preview hostname")
				}
				return d.ID, "https://" + d.URL, nil
			case "BUILDING", "INITIALIZING", "QUEUED":
			default:
				return "", "", fmt.Errorf("Vercel deployment %s is %q; inspect it in the dashboard", d.ID, d.State)
			}
		}
		select {
		case <-ctx.Done():
			return "", "", fmt.Errorf("Vercel Preview attempt %s is not verified: %w", attempt, ctx.Err())
		case <-ticker.C:
		}
	}
}

func (c *Client) VerifySmoke(ctx context.Context, previewURL, bypass string) error {
	return c.verifySmoke(ctx, previewURL, bypass, "Preview")
}

func (c *Client) VerifyProductionSmoke(ctx context.Context, deployURL, bypass string) error {
	return c.verifySmoke(ctx, deployURL, bypass, "Production")
}

func (c *Client) verifySmoke(ctx context.Context, deployURL, bypass, environment string) error {
	var response struct{ Message string }
	if err := c.get(ctx, deployURL+smokePath, "verify "+environment+" smoke route", "x-vercel-protection-bypass", bypass, &response); err != nil {
		return err
	}
	if response.Message != smokeMessage {
		return fmt.Errorf("Vercel %s did not return the expected smoke fixture", environment)
	}
	return nil
}

func (c *Client) get(ctx context.Context, address, operation, header, value string, result any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return fmt.Errorf("Vercel %s: invalid request", operation)
	}
	if value != "" {
		request.Header.Set(header, value)
	}
	response, err := c.http.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("Vercel %s: request failed", operation)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return &integrations.AccessDenied{Provider: "Vercel", Operation: operation, Status: response.StatusCode}
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Vercel %s: HTTP %d", operation, response.StatusCode)
	}
	if err := json.NewDecoder(response.Body).Decode(result); err != nil {
		return fmt.Errorf("Vercel %s: invalid response", operation)
	}
	return nil
}
