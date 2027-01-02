package supabase

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func (c *Client) WaitReady(ctx context.Context, ref string) error {
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		var services []serviceHealth
		status, err := c.request(ctx, "check service health", http.MethodGet, projectPath+"/"+ref+healthPath, nil, &services)
		switch {
		case err == nil:
			var db, rest bool
			for _, service := range services {
				if service.Healthy && service.Status == ActiveHealthy {
					db = db || service.Name == dbService
					rest = rest || service.Name == restService
				}
			}
			if db && rest {
				return nil
			}
		case status != 0 && status != http.StatusNotFound && status != http.StatusTooManyRequests && status < http.StatusInternalServerError:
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

	var keys []apiKey
	_, err := c.request(ctx, "list API keys", http.MethodGet, path+"?reveal=false", nil, &keys)
	if err != nil {
		return "", err
	}
	var key apiKey
	for _, candidate := range keys {
		if candidate.Type != publishableKeyType {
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
	if kind != publishableKeyType || !ValidPublishableKey(key) {
		return "", fmt.Errorf("Supabase returned an invalid publishable key")
	}
	return key, nil
}
