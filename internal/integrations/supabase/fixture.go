package supabase

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WaitForFixture checks Data API access with the same credential the app uses.
func (c *Client) WaitForFixture(ctx context.Context, ref, key string) error {
	ctx, cancel := context.WithTimeout(ctx, fixtureTimeout)
	defer cancel()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		status, err := c.readFixture(ctx, ref, key)
		if err == nil {
			return nil
		}
		// PostgREST can take time to load the new schema into its cache.
		if status != 0 && status != http.StatusNotFound && status != http.StatusTooManyRequests && status < 500 {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for Supabase smoke fixture: %w (last result: %v)", ctx.Err(), err)
		case <-ticker.C:
		}
	}
}

func (c *Client) readFixture(ctx context.Context, ref, key string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ProjectURL(ref)+fixturePath, nil)
	if err != nil {
		return 0, fmt.Errorf("build Supabase smoke fixture request")
	}
	req.Header.Set("apikey", key)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("Supabase smoke fixture request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, fmt.Errorf("read Supabase smoke fixture: HTTP %d", resp.StatusCode)
	}
	var rows []struct{ Message string }
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil || len(rows) != 1 || rows[0].Message != fixtureMessage {
		return resp.StatusCode, fmt.Errorf("Supabase Data API did not return the expected smoke fixture")
	}
	return resp.StatusCode, nil
}
