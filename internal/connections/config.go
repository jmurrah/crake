// Package connections reads project connection declarations and verifies scoped access.
package connections

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	vercelapi "github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold"
	supabase "github.com/jmurrah/crake/internal/scaffold/providers/supabase"
	vercel "github.com/jmurrah/crake/internal/scaffold/providers/vercel"
	"go.yaml.in/yaml/v3"
)

const (
	manifestFile     = "platform.yaml"
	manifestVersion  = 1
	maxManifestBytes = 128 * 1024
)

var (
	connectionName = regexp.MustCompile("^[a-z][a-z0-9_-]{0,63}$")
	identifier     = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$")
	envName        = regexp.MustCompile("^[A-Z_][A-Z0-9_]*$")
)

type Connection struct {
	Provider  string   `yaml:"provider"`
	ProjectID string   `yaml:"project_id"`
	Account   string   `yaml:"account"`
	AuthEnv   string   `yaml:"auth_env,omitempty"`
	Scope     []string `yaml:"scope,omitempty"`
}

type NamedConnection struct {
	Name string
	Connection
	Problem string
}

type projectIdentity struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
}

type manifest struct {
	Version     int                   `yaml:"version"`
	Project     projectIdentity       `yaml:"project"`
	Connections map[string]Connection `yaml:"connections"`
	// Resources is inventory only. Commands resolve targets from Connections.
	Resources map[string]ProjectTarget `yaml:"resources,omitempty"`
}

// Read uses the project manifest when present, otherwise the current scaffold receipts.
func Read(directory string) ([]NamedConnection, error) {
	entries, err := ReadDeclared(directory)
	if entries == nil && err == nil {
		return readReceipts(directory)
	}
	return entries, err
}

// ReadDeclared returns nil when the manifest is absent.
func ReadDeclared(directory string) ([]NamedConnection, error) {
	dir, err := os.Stat(directory)
	if err != nil || !dir.IsDir() {
		return nil, fmt.Errorf("project directory is unavailable: %s", directory)
	}
	path := filepath.Join(directory, manifestFile)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect %s: %w", manifestFile, err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxManifestBytes {
		return nil, fmt.Errorf("%s must be a regular file smaller than %d bytes", manifestFile, maxManifestBytes)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", manifestFile, err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxManifestBytes+1))
	if err != nil || len(data) > maxManifestBytes {
		return nil, fmt.Errorf("could not read %s within the size limit", manifestFile)
	}

	var document yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("invalid %s", manifestFile)
	}
	if err := validateNode(&document); err != nil {
		return nil, err
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%s must contain one YAML document", manifestFile)
	}

	var config manifest
	decoder = yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil {
		// YAML errors can include values from the file.
		return nil, fmt.Errorf("invalid fields or duplicate keys in %s", manifestFile)
	}
	if config.Version != manifestVersion {
		return nil, fmt.Errorf("unsupported %s version %d", manifestFile, config.Version)
	}
	names := make([]string, 0, len(config.Connections))
	for name := range config.Connections {
		names = append(names, name)
	}
	slices.Sort(names)
	result := make([]NamedConnection, 0, len(names))
	for _, name := range names {
		connection := config.Connections[name]
		entry := NamedConnection{Name: name, Connection: connection}
		if !connectionName.MatchString(name) {
			return nil, fmt.Errorf("invalid connection name in %s", manifestFile)
		}
		if !connectionName.MatchString(connection.Provider) || !identifier.MatchString(connection.ProjectID) ||
			(connection.Account != "" && !identifier.MatchString(connection.Account)) ||
			(connection.AuthEnv != "" && !envName.MatchString(connection.AuthEnv)) {
			entry.Problem = "invalid connection name, provider, project ID, or auth_env"
		}
		result = append(result, entry)
	}
	return result, nil
}

func validateNode(node *yaml.Node) error {
	allowedTag := false
	switch node.Tag {
	case "", "!!map", "!!seq", "!!str", "!!int", "!!bool", "!!null", "!!float":
		allowedTag = true
	}
	if node.Kind == yaml.AliasNode || node.Anchor != "" || !allowedTag {
		return fmt.Errorf("%s does not allow aliases, anchors, or custom tags", manifestFile)
	}
	for _, child := range node.Content {
		if err := validateNode(child); err != nil {
			return err
		}
	}
	return nil
}

func readReceipts(directory string) ([]NamedConnection, error) {
	var result []NamedConnection
	ref, err := supabase.ReadProjectRef(directory)
	if err == nil {
		result = append(result, NamedConnection{Name: "supabase", Connection: Connection{
			Provider: "supabase", ProjectID: ref, AuthEnv: supabaseapi.AccessTokenEnv,
		}})
	} else if !errors.Is(err, os.ErrNotExist) {
		result = append(result, NamedConnection{Name: "supabase", Connection: Connection{Provider: "supabase"}, Problem: "invalid Supabase receipt"})
	}
	target, err := vercel.ReadTarget(directory)
	if err == nil {
		result = append(result, NamedConnection{Name: "vercel", Connection: Connection{
			Provider: "vercel", ProjectID: target.Project, Account: target.Team, AuthEnv: vercelapi.TokenEnv,
		}})
	} else if !errors.Is(err, os.ErrNotExist) {
		result = append(result, NamedConnection{Name: "vercel", Connection: Connection{Provider: "vercel"}, Problem: "invalid Vercel receipt"})
	}
	return result, nil
}

// ProjectTarget is the credential-free metadata written by guided init.
type ProjectTarget struct {
	Provider  string `yaml:"provider"`
	ProjectID string `yaml:"project_id"`
	Account   string `yaml:"account"`
}

// WriteNew records verified targets and app bindings without replacing edits.
func WriteNew(directory, name string, bindings, resources map[string]ProjectTarget) error {
	config := struct {
		Version     int                      `yaml:"version"`
		Project     projectIdentity          `yaml:"project"`
		Connections map[string]ProjectTarget `yaml:"connections"`
		Resources   map[string]ProjectTarget `yaml:"resources,omitempty"`
	}{
		Version: manifestVersion, Project: projectIdentity{ID: name, Name: name},
		Connections: bindings, Resources: resources,
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}
	return scaffold.WriteStarterFile(directory, manifestFile, string(data))
}
