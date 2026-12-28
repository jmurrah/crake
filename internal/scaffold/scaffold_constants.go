package scaffold

import "regexp"

const (
	maxProjectNameLength = 214
	scaffoldDirMode      = 0o755

	goModuleFile    = "go.mod"
	crakeModulePath = "github.com/jmurrah/crake"

	// LocalTestAppsDir holds generated apps when Crake runs from its checkout.
	LocalTestAppsDir = ".test-apps"

	nodeExecutable         = "node"
	npxExecutable          = "npx"
	nextInitializerPackage = "create-next-app@latest"
)

var (
	projectName       = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")
	windowsDeviceName = regexp.MustCompile("^(con|prn|aux|nul|com[1-9]|lpt[1-9])$")
)
