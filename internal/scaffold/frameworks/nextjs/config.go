package nextjs

import (
	"fmt"
	"regexp"
)

// Config contains the choices passed to create-next-app.
type Config struct {
	Language        string
	PackageManager  string
	Linter          string
	ReactCompiler   bool
	Tailwind        bool
	SourceDirectory bool
	CacheComponents bool
	ImportAlias     string
}

// DefaultConfig follows the upstream recommended settings.
func DefaultConfig() Config {
	return Config{
		Language: TypeScript, PackageManager: NPM, Linter: ESLint,
		Tailwind: true, CacheComponents: true, ImportAlias: "@/*",
	}
}

var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_@~#.-]+/\*$`)

func (c Config) Validate() error {
	if c.Language != TypeScript && c.Language != JavaScript {
		return fmt.Errorf("unsupported Next.js language %q", c.Language)
	}
	if c.PackageManager != NPM && c.PackageManager != PNPM && c.PackageManager != Yarn && c.PackageManager != Bun {
		return fmt.Errorf("unsupported package manager %q", c.PackageManager)
	}
	if c.Linter != ESLint && c.Linter != Biome && c.Linter != NoLinter {
		return fmt.Errorf("unsupported linter %q", c.Linter)
	}
	if !aliasPattern.MatchString(c.ImportAlias) {
		return fmt.Errorf("import alias must be a safe prefix ending in /*, such as @/*")
	}
	return nil
}

func (c Config) arguments() []string {
	args := []string{"--app", "--disable-git", "--yes", "--no-agents-md", "--no-agent-feedback", "--use-" + c.PackageManager, "--import-alias", c.ImportAlias}
	if c.Language == JavaScript {
		args = append(args, "--js")
	} else {
		args = append(args, "--ts")
	}
	switch c.Linter {
	case ESLint:
		args = append(args, "--eslint")
	case Biome:
		args = append(args, "--biome")
	default:
		args = append(args, "--no-linter")
	}
	for _, option := range []struct {
		flag string
		on   bool
	}{
		{"react-compiler", c.ReactCompiler}, {"tailwind", c.Tailwind},
		{"src-dir", c.SourceDirectory}, {"cache-components", c.CacheComponents},
	} {
		flag := "--" + option.flag
		if !option.on {
			flag = "--no-" + option.flag
		}
		args = append(args, flag)
	}
	return args
}

// Extension matches the language selected for the generated app.
func (c Config) Extension() string {
	if c.Language == JavaScript {
		return ".js"
	}
	return ".ts"
}

func (c Config) managerGuide() string {
	switch c.PackageManager {
	case PNPM:
		return "https://pnpm.io/installation"
	case Yarn:
		return "https://yarnpkg.com/getting-started/install"
	case Bun:
		return "https://bun.sh/docs/installation"
	default:
		return "https://nodejs.org/en/download"
	}
}
