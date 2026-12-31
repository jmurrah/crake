package supabase

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/scaffold"
)

// ReadProjectRef returns the recorded Supabase project ref for the app.
func ReadProjectRef(destination string) (string, error) {
	record, err := os.ReadFile(filepath.Join(destination, projectRefFile))
	if err != nil {
		return "", fmt.Errorf("read recorded Supabase project ref: %w", err)
	}
	ref := strings.TrimSpace(string(record))
	if !supabaseapi.ValidRef(ref) {
		return "", fmt.Errorf("invalid recorded Supabase project ref in %s", destination)
	}
	return ref, nil
}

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
		case appSupabaseURL:
			if foundURL {
				return "", "", fmt.Errorf("duplicate Supabase URL in %s", localEnvFile)
			}
			url, foundURL = value, true
		case appSupabaseKey:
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

// RecordProjectRef makes a confirmed project available to existing Crake workflows.
func RecordProjectRef(destination, ref string) error {
	if !supabaseapi.ValidRef(ref) {
		return fmt.Errorf("invalid Supabase project ref")
	}
	return scaffold.WriteStarterFile(destination, projectRefFile, ref+"\n")
}
