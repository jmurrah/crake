package supabase

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/jmurrah/crake/internal/integrations"
)

func (c *Client) Organizations(ctx context.Context) ([]Organization, error) {
	var organizations []Organization
	_, err := c.request(ctx, "list organizations", http.MethodGet, organizationsPath, nil, &organizations)
	return organizations, err
}

func (c *Client) Regions(ctx context.Context, organization string) ([]Region, error) {
	var regions regionInventory
	path := projectPath + regionsPath + url.QueryEscape(organization)
	_, err := c.request(ctx, "list available regions", http.MethodGet, path, nil, &regions)
	return regions.All.Specific, err
}

func (c *Client) ProjectNamed(ctx context.Context, organization, name string) (bool, error) {
	path := organizationsPath + "/" + url.PathEscape(organization) + organizationProjectsPath
	query := url.Values{"search": {name}, "limit": {projectPageSize}}
	for offset := 0; ; {
		query.Set("offset", strconv.Itoa(offset))
		var page projectInventory
		if _, err := c.request(ctx, "check project name", http.MethodGet, path+"?"+query.Encode(), nil, &page); err != nil {
			return false, err
		}
		if page.Projects == nil || page.Pagination == nil || page.Pagination.Offset != offset {
			return false, fmt.Errorf("Supabase project inventory did not confirm the requested page")
		}
		for _, project := range page.Projects {
			if project.Name == name {
				return true, nil
			}
		}
		offset += len(page.Projects)
		if offset >= page.Pagination.Count {
			return false, nil
		}
		if len(page.Projects) == 0 {
			return false, fmt.Errorf("Supabase project pagination did not advance")
		}
	}
}

func (c *Client) DeleteProject(ctx context.Context, ref, organization string) error {
	if !ValidRef(ref) || organization == "" {
		return fmt.Errorf("invalid Supabase cleanup target")
	}
	path := projectPath + "/" + ref
	var project projectIdentity
	status, err := c.request(ctx, "verify cleanup target", http.MethodGet, path, nil, &project)
	if status == http.StatusNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if project.Ref != ref || project.Organization != organization {
		return fmt.Errorf("Supabase cleanup target identity did not match")
	}
	status, err = c.request(ctx, "delete project", http.MethodDelete, path, nil, nil)
	if status == http.StatusNotFound {
		return nil
	}
	return err
}

// ProjectDashboardURL opens the project in the Supabase dashboard.
func ProjectDashboardURL(ref string) string {
	if !ValidRef(ref) {
		return ""
	}
	return dashboardURL + ref
}

func ProjectURL(ref string) string {
	return "https://" + ref + projectURLSuffix
}

func (c *Client) Create(ctx context.Context, name, org, region, password string) (string, error) {
	var project projectCreateResult
	body := map[string]any{
		"name": name, "organization_slug": org, "db_pass": password,
		"region_selection": map[string]string{"type": "specific", "code": region},
	}
	status, err := c.request(ctx, "create project", http.MethodPost, projectPath, body, &project)
	if err != nil {
		switch status {
		case 400, 401, 402, 403, 404, 409, 422:
			return "", &integrations.CreateRejected{Cause: err}
		default:
			return "", err
		}
	}
	if !ValidRef(project.Ref) {
		return "", fmt.Errorf("Supabase returned an invalid project ref")
	}
	return project.Ref, nil
}

// ProjectStatus verifies access to the specified project and returns its provider status.
func (c *Client) ProjectStatus(ctx context.Context, ref, organization string) (string, error) {
	if !ValidRef(ref) {
		return "", fmt.Errorf("invalid Supabase project ref")
	}
	var project projectStatusResult
	if _, err := c.request(ctx, "read project", http.MethodGet, projectPath+"/"+ref, nil, &project); err != nil {
		return "", err
	}
	if project.Ref != ref || (organization != "" && project.Organization != organization) || !projectStatusValue.MatchString(project.Status) {
		return "", fmt.Errorf("Supabase project identity or status did not match")
	}
	return project.Status, nil
}
