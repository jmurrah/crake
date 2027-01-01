package supabase

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func ValidPublishableKey(key string) bool {
	return keyValue.MatchString(key)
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
		status, err := c.request(ctx, "check service health", http.MethodGet, projectPath+"/"+ref+healthPath, nil, &services)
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
	_, err := c.request(ctx, "list API keys", http.MethodGet, path+"?reveal=false", nil, &keys)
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
		_, err = c.request(ctx, "read publishable key", http.MethodGet, path+"/"+candidate.ID+"?reveal=true", nil, &key)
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
