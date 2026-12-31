package supabase

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type Organization struct {
	Name string
	Slug string
}

type Region struct {
	Name string
	Code string
}

func (c *Client) Organizations(ctx context.Context) ([]Organization, error) {
	var organizations []Organization
	_, err := c.request(ctx, "list organizations", http.MethodGet, "/v1/organizations", nil, "", &organizations)
	return organizations, err
}

func (c *Client) Regions(ctx context.Context, organization string) ([]Region, error) {
	var regions struct {
		All struct{ Specific []Region }
	}
	path := projectPath + "/available-regions?organization_slug=" + url.QueryEscape(organization)
	_, err := c.request(ctx, "list available regions", http.MethodGet, path, nil, "", &regions)
	return regions.All.Specific, err
}

func (c *Client) ProjectNamed(ctx context.Context, organization, name string) (bool, error) {
	path := "/v1/organizations/" + url.PathEscape(organization) + "/projects"
	query := url.Values{"search": {name}, "limit": {"50"}}
	for offset := 0; ; {
		query.Set("offset", strconv.Itoa(offset))
		var page struct {
			Projects   []struct{ Name string }
			Pagination *struct{ Count, Offset int }
		}
		if _, err := c.request(ctx, "check project name", http.MethodGet, path+"?"+query.Encode(), nil, "", &page); err != nil {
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
	var project struct {
		Ref          string
		Organization string `json:"organization_slug"`
	}
	status, err := c.request(ctx, "verify cleanup target", http.MethodGet, path, nil, "", &project)
	if status == http.StatusNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if project.Ref != ref || project.Organization != organization {
		return fmt.Errorf("Supabase cleanup target identity did not match")
	}
	status, err = c.request(ctx, "delete project", http.MethodDelete, path, nil, "", nil)
	if status == http.StatusNotFound {
		return nil
	}
	return err
}
