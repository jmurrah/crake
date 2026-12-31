package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jmurrah/crake/internal/integrations"
)

type Client struct {
	token string
	url   string
	http  *http.Client
}

func New(token string) *Client {
	return &Client{token: token, url: managementURL, http: &http.Client{
		Timeout: requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

func ValidRef(ref string) bool {
	return projectRef.MatchString(ref)
}

func ValidPublishableKey(key string) bool {
	return keyValue.MatchString(key)
}

func ProjectURL(ref string) string {
	return "https://" + ref + ".supabase.co"
}

// Account verifies the Management API credential and returns its account email.
func (c *Client) Account(ctx context.Context) (string, error) {
	if strings.HasPrefix(c.token, "sb_publishable_") || strings.HasPrefix(c.token, "sb_secret_") {
		return "", fmt.Errorf("Supabase project API keys cannot sign in. Use browser sign-in or a personal access token from %s", PersonalAccessTokensURL)
	}
	var profile struct {
		Email string `json:"primary_email"`
	}
	if status, err := c.request(ctx, "verify account", http.MethodGet, profilePath, nil, "", &profile); err != nil {
		switch status {
		case http.StatusUnauthorized:
			return "", fmt.Errorf("Supabase rejected the access token (401). Sign in again or check that the personal access token is valid: %s", PersonalAccessTokensURL)
		case http.StatusForbidden:
			return "", fmt.Errorf("Supabase denied account access (403). Check the personal access token permissions: %s", PersonalAccessTokensURL)
		default:
			return "", err
		}
	}
	if profile.Email == "" {
		return "", fmt.Errorf("Supabase profile is missing the account email")
	}
	return profile.Email, nil
}

func (c *Client) Create(ctx context.Context, name, org, region, password string) (string, error) {
	var project struct {
		Ref string
	}
	body := map[string]any{
		"name": name, "organization_slug": org, "db_pass": password,
		"region_selection": map[string]string{"type": "specific", "code": region},
	}
	status, err := c.request(ctx, "create project", http.MethodPost, projectPath, body, "", &project)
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
	var project struct {
		Ref          string
		Organization string `json:"organization_slug"`
		Status       string
	}
	if _, err := c.request(ctx, "read project", http.MethodGet, projectPath+"/"+ref, nil, "", &project); err != nil {
		return "", err
	}
	if project.Ref != ref || (organization != "" && project.Organization != organization) || !projectStatusValue.MatchString(project.Status) {
		return "", fmt.Errorf("Supabase project identity or status did not match")
	}
	return project.Status, nil
}

// VerifyProject checks an operator-supplied recovery ref before it becomes the local receipt.
func (c *Client) VerifyProject(ctx context.Context, ref, name, org string) error {
	if org == "" {
		return fmt.Errorf("set %s to verify a recovered Supabase project", OrgEnv)
	}
	var projects []struct {
		Ref  string
		Name string
		Org  string `json:"organization_slug"`
	}
	if _, err := c.request(ctx, "verify recovered project", http.MethodGet, projectPath, nil, "", &projects); err != nil {
		return err
	}
	for _, project := range projects {
		if project.Ref == ref && project.Name == name && project.Org == org {
			return nil
		}
	}
	return fmt.Errorf("Supabase project %s was not verified for app %q and organization %q", ref, name, org)
}

func (c *Client) WaitReady(ctx context.Context, ref string) error {
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		var services []struct {
			Name    string
			Status  string
			Healthy bool
		}
		status, err := c.request(ctx, "check service health", http.MethodGet, projectPath+"/"+ref+healthPath, nil, "", &services)
		switch {
		case err == nil:
			var db, rest bool
			for _, service := range services {
				if service.Healthy && service.Status == activeHealthy {
					db = db || service.Name == "db"
					rest = rest || service.Name == "rest"
				}
			}
			if db && rest {
				return nil
			}
		case status != 0 && status != http.StatusNotFound && status != http.StatusTooManyRequests && status < 500:
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for Supabase database and REST services: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

func (c *Client) PublishableKey(ctx context.Context, ref string) (string, error) {
	path := projectPath + "/" + ref + apiKeysPath
	type apiKey struct {
		ID   string
		Type string
		Key  string `json:"api_key"`
	}
	var keys []apiKey
	_, err := c.request(ctx, "list API keys", http.MethodGet, path+"?reveal=false", nil, "", &keys)
	if err != nil {
		return "", err
	}
	var key apiKey
	for _, candidate := range keys {
		if candidate.Type != "publishable" {
			continue
		}
		if ValidPublishableKey(candidate.Key) {
			return candidate.Key, nil
		}
		if !apiKeyID.MatchString(candidate.ID) {
			return "", fmt.Errorf("Supabase returned an invalid publishable key ID")
		}
		_, err = c.request(ctx, "read publishable key", http.MethodGet, path+"/"+candidate.ID+"?reveal=true", nil, "", &key)
		return checkedPublishableKey(key.Type, key.Key, err)
	}
	return "", fmt.Errorf("Supabase project %s has no publishable key", ref)
}

func checkedPublishableKey(kind, key string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if kind != "publishable" || !ValidPublishableKey(key) {
		return "", fmt.Errorf("Supabase returned an invalid publishable key")
	}
	return key, nil
}

func (c *Client) MigrationVersion(ctx context.Context, ref, name string) (string, error) {
	var migrations []struct {
		Name    string
		Version string
	}
	path := projectPath + "/" + ref + migrationsPath
	if _, err := c.request(ctx, "list migrations", http.MethodGet, path, nil, "", &migrations); err != nil {
		return "", err
	}
	for _, migration := range migrations {
		if migration.Name == name {
			if !version.MatchString(migration.Version) {
				return "", fmt.Errorf("Supabase returned an invalid migration version")
			}
			return migration.Version, nil
		}
	}
	return "", nil
}

func (c *Client) ApplyMigration(ctx context.Context, ref, name, query string) (string, error) {
	path := projectPath + "/" + ref + migrationsPath
	body := map[string]string{"name": name, "query": query}
	if _, err := c.request(ctx, "apply starter migration", http.MethodPost, path, body, name, nil); err != nil {
		return "", err
	}
	applied, err := c.MigrationVersion(ctx, ref, name)
	if err == nil && applied == "" {
		err = fmt.Errorf("Supabase migration history is missing the starter migration")
	}
	return applied, err
}

// request reports the operation and status without exposing provider response bodies.
func (c *Client) request(ctx context.Context, operation, method, path string, body any, idempotencyKey string, result any) (int, error) {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return 0, fmt.Errorf("Supabase %s: encode request", operation)
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url+path, bytes.NewReader(payload))
	if err != nil {
		return 0, fmt.Errorf("Supabase %s: build request", operation)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if idempotencyKey != "" {
		req.Header.Set(idempotencyHeader, idempotencyKey)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
		return 0, fmt.Errorf("Supabase %s: request failed", operation)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return resp.StatusCode, &integrations.AccessDenied{Provider: "Supabase", Operation: operation, Status: resp.StatusCode}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("Supabase %s: HTTP %d", operation, resp.StatusCode)
	}
	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return resp.StatusCode, fmt.Errorf("Supabase %s: invalid response", operation)
		}
	}
	return resp.StatusCode, nil
}
