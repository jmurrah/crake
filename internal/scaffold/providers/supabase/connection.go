package supabase

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jmurrah/crake/internal/integrations"
	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
)

// ReadPublicConfig returns the generated app's Supabase URL and publishable key for ref.
func ReadPublicConfig(destination, ref string) (string, string, error) {
	data, err := os.ReadFile(filepath.Join(destination, localEnvFile))
	if err != nil {
		return "", "", fmt.Errorf("read the connected app's Supabase settings: %w", err)
	}
	var url, key string
	var foundURL, foundKey bool
	for _, line := range strings.Split(string(data), "\n") {
		name, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch name {
		case integrations.NextSupabaseURLEnv:
			if foundURL {
				return "", "", fmt.Errorf("duplicate Supabase URL in %s", localEnvFile)
			}
			url, foundURL = value, true
		case integrations.NextSupabaseKeyEnv:
			if foundKey {
				return "", "", fmt.Errorf("duplicate Supabase publishable key in %s", localEnvFile)
			}
			key, foundKey = value, true
		}
	}
	if url != supabaseapi.ProjectURL(ref) || !supabaseapi.ValidPublishableKey(key) {
		return "", "", fmt.Errorf("Supabase settings in %s do not match the generated app", localEnvFile)
	}
	return url, key, nil
}
