package nextjs

import "regexp"

const (
	TypeScript = "typescript"
	JavaScript = "javascript"
	NPM        = "npm"
	PNPM       = "pnpm"
	Yarn       = "yarn"
	Bun        = "bun"
	ESLint     = "eslint"
	Biome      = "biome"
	NoLinter   = "none"
	appDirMode = 0o755

	nodeExecutable         = "node"
	nodeInstallHelp        = "install Node.js LTS with npm from https://nodejs.org/en/download"
	npxExecutable          = "npx"
	npmExecutable          = "npm"
	nextInitializerPackage = "create-next-app"
	nextPackageManifest    = "node_modules/next/package.json"
)

var packageVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?(?:\+[A-Za-z0-9.-]+)?$`)
