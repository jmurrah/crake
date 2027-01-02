package scaffold

const (
	maxProjectNameLength = 214
	scaffoldDirMode      = 0o755

	appPackageFile    = "package.json"
	starterTempPrefix = ".crake-starter-*"

	goModuleFile    = "go.mod"
	crakeModulePath = "github.com/jmurrah/crake"

	// LocalTestAppsDir holds generated apps when Crake runs from its checkout.
	LocalTestAppsDir = ".test-apps"
)
