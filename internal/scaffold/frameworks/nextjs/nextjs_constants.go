package nextjs

import "regexp"

const (
	appDirMode = 0o755
	appDir     = "app"
	sourceDir  = "src"

	nodeExecutable         = "node"
	nodeInstallHelp        = "install Node.js LTS with npm from https://nodejs.org/en/download"
	npxExecutable          = "npx"
	npmExecutable          = "npm"
	nextInitializerPackage = "create-next-app"
	nextPackageManifest    = "node_modules/next/package.json"
)

var packageVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?(?:\+[A-Za-z0-9.-]+)?$`)
