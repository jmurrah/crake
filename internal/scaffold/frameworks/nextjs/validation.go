package nextjs

import (
	"fmt"
	"regexp"
)

var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_@~#.-]+/\*$`)

var packageVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?(?:\+[A-Za-z0-9.-]+)?$`)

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
