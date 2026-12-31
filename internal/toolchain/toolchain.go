// Package toolchain installs and resolves the external tools pinned by a Crake build.
package toolchain

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/jmurrah/crake/internal/integrations"
)

const (
	Supabase = "supabase"
	Vercel   = "vercel"

	CacheEnv     = "CRAKE_CACHE_DIR"
	cacheName    = "crake"
	toolsDir     = "tools"
	SetupCommand = "crake tools setup"
	SetupDocs    = "https://github.com/jmurrah/crake/blob/main/README.md#managed-tools-and-offline-docs"
)

//go:embed tools.json
var pins []byte

type artifact struct {
	URL      string
	Checksum string
	Member   string
}

type Tool struct {
	Name      string `json:"-"`
	Version   string
	Artifacts map[string]artifact
}

func Select(name string) (Tool, error) {
	var tools map[string]Tool
	if err := json.Unmarshal(pins, &tools); err != nil {
		return Tool{}, fmt.Errorf("read embedded tool pins: %w", err)
	}
	tool, ok := tools[name]
	if !ok {
		return Tool{}, fmt.Errorf("unknown managed tool %q", name)
	}
	tool.Name = name
	return tool, nil
}

func (t Tool) currentArtifact() (artifact, error) {
	return t.artifactFor(runtime.GOOS + "/" + runtime.GOARCH)
}

func (t Tool) artifactFor(platform string) (artifact, error) {
	a, ok := t.Artifacts[platform]
	if !ok {
		return artifact{}, fmt.Errorf("%s %s has no pinned archive for %s", t.Name, t.Version, platform)
	}
	return a, nil
}

func cacheDir() (string, error) {
	if override := os.Getenv(CacheEnv); override != "" {
		if !filepath.IsAbs(override) {
			return "", fmt.Errorf("%s must be an absolute path", CacheEnv)
		}
		return filepath.Clean(override), nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, cacheName), nil
}

// ExecutablePath returns the expected path even before setup materializes it.
func (t Tool) ExecutablePath() (string, error) {
	a, err := t.currentArtifact()
	if err != nil {
		return "", err
	}
	root, err := cacheDir()
	if err != nil {
		return "", err
	}
	_, digest, _ := strings.Cut(a.Checksum, ":")
	if len(digest) < 16 {
		return "", fmt.Errorf("invalid embedded checksum for %s", t.Name)
	}
	return filepath.Join(root, toolsDir, t.Name, t.Version+"-"+digest[:16], path.Base(a.Member)), nil
}

// Lookup resolves the pinned executable and unpacks it offline from a release build when needed.
func Lookup(ctx context.Context, name string) (string, error) {
	tool, err := Select(name)
	if err != nil {
		return "", err
	}
	executable, err := tool.ExecutablePath()
	if err != nil {
		return "", err
	}
	err = checkExecutable(executable)
	if err == nil {
		return executable, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if bundledArchives[name] == "" {
		return "", &integrations.InstallRequired{
			Title:        fmt.Sprintf("This Crake build needs its pinned %s CLI %s", tool.Name, tool.Version),
			Instructions: "Download a Crake release to get the provider CLIs bundled with it.",
			Action:       "Source build only", Commands: []string{SetupCommand + " " + tool.Name}, Docs: SetupDocs,
		}
	}
	if err := tool.Install(ctx, nil); err != nil {
		return "", fmt.Errorf("prepare bundled %s CLI %s: %w", tool.Name, tool.Version, err)
	}
	return executable, nil
}

func checkExecutable(file string) error {
	info, err := os.Lstat(file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm()&0111 == 0) {
		return fmt.Errorf("invalid managed executable at %s", file)
	}
	return nil
}
