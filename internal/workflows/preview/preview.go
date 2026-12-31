// Package preview selects the hosting connection and runs its deployment adapter.
package preview

import (
	"context"
	"fmt"

	"github.com/jmurrah/crake/internal/connections"
	"github.com/jmurrah/crake/internal/scaffold"
)

func Run(ctx context.Context, root, app, name string, resume bool, getenv func(string) string, progress func(string)) (string, error) {
	directory, _, err := scaffold.Destination(root, app)
	if err != nil {
		return "", err
	}
	entries, err := connections.ReadDeclared(directory)
	if err != nil {
		return "", err
	}
	if entries == nil && name == "" {
		var legacy deployFunc
		for _, host := range hosts {
			if host.legacy == nil || !host.legacy(directory, getenv) {
				continue
			}
			if legacy != nil {
				return "", fmt.Errorf("multiple legacy hosting targets found; declare the hosting connection in platform.yaml")
			}
			legacy = host.deploy
		}
		if legacy != nil {
			return legacy(ctx, directory, app, nil, resume, getenv, progress)
		}
	}

	var selected *connections.NamedConnection
	for _, entry := range entries {
		if name != "" && entry.Name != name {
			continue
		}
		if name == "" && hosts[entry.Provider].deploy == nil {
			continue
		}
		if selected != nil {
			return "", fmt.Errorf("multiple hosting connections are configured; select one with --connection")
		}
		selected = &entry
	}
	if selected == nil {
		if name != "" {
			return "", fmt.Errorf("connection %q not found in the project manifest", name)
		}
		return "", fmt.Errorf("no hosting connection with preview support; check the project's connections")
	}
	if selected.Problem != "" {
		return "", fmt.Errorf("connection %q: %s", selected.Name, selected.Problem)
	}
	deploy := hosts[selected.Provider].deploy
	if deploy == nil {
		return "", fmt.Errorf("connection %q uses provider %q, which does not support previews in Crake", selected.Name, selected.Provider)
	}
	return deploy(ctx, directory, app, selected, resume, getenv, progress)
}
