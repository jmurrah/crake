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

	"github.com/jmurrah/crake/internal/scaffold"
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
)

type Connection struct {
	Provider  string `yaml:"provider"`
	ProjectID string `yaml:"project_id"`
	Account   string `yaml:"account"`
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
}

// Read returns declared connections, or nil when the manifest is absent.
func Read(directory string) ([]NamedConnection, error) {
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
			(connection.Account != "" && !identifier.MatchString(connection.Account)) {
			entry.Problem = "invalid connection name, provider, project ID, or account"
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

// WriteNew records verified targets and app bindings without replacing edits.
func WriteNew(directory, name string, bindings map[string]Connection) error {
	config := manifest{
		Version: manifestVersion, Project: projectIdentity{ID: name, Name: name},
		Connections: bindings,
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}
	return scaffold.WriteStarterFile(directory, manifestFile, string(data))
}
