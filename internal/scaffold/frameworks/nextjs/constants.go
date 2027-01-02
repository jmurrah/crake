package nextjs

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
	nodeInstallHelp        = "install Node.js LTS with npm from " + nodeInstallURL
	npxExecutable          = "npx"
	npmExecutable          = NPM
	nextInitializerPackage = "create-next-app"
	nextPackageManifest    = "node_modules/next/package.json"
)

const (
	DefaultImportAlias  = "@/*"
	pnpmInstallURL      = "https://pnpm.io/installation"
	yarnInstallURL      = "https://yarnpkg.com/getting-started/install"
	bunInstallURL       = "https://bun.sh/docs/installation"
	nodeInstallURL      = "https://nodejs.org/en/download"
	agentsFile          = "AGENTS.md"
	javascriptExtension = ".js"
	typescriptExtension = ".ts"
)

const (
	appFlag              = "--app"
	disableGitFlag       = "--disable-git"
	yesFlag              = "--yes"
	noAgentsFlag         = "--no-agents-md"
	noFeedbackFlag       = "--no-agent-feedback"
	useManagerPrefix     = "--use-"
	importAliasFlag      = "--import-alias"
	jsFlag               = "--js"
	tsFlag               = "--ts"
	eslintFlag           = "--eslint"
	biomeFlag            = "--biome"
	noLinterFlag         = "--no-linter"
	compilerOption       = "react-compiler"
	tailwindOption       = "tailwind"
	sourceOption         = "src-dir"
	cacheOption          = "cache-components"
	optionPrefix         = "--"
	disabledOptionPrefix = "--no-"
	npmViewCommand       = "view"
	npmVersionField      = "version"
	npmJSONFlag          = "--json"
	latestVersionTag     = "@latest"
	addCommand           = "add"
	installCommand       = "install"
)
