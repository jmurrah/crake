package initapp

import "time"

const (
	signInOption = "login"
	tokenOption  = "token"
)

const (
	showTerminalCursor = "\x1b[?25h"
	hideTerminalCursor = "\x1b[?25l"
	querySyncOutput    = "\x1b[?2026$p"
	queryUnicodeMode   = "\x1b[?2027$p"
)

const (
	noneOption     = "none"
	nextOption     = "nextjs"
	supabaseOption = "supabase"
	vercelOption   = "vercel"
	skipDeployment = "skip"
	deployNow      = "deploy"
	keepOption     = "keep"
	retryOption    = "retry"
	cleanupOption  = "cleanup"
	guidedDocs     = "https://github.com/jmurrah/crake#guided-init"
)

const (
	plainPromptsEnv     = "CRAKE_PLAIN_PROMPTS"
	plainPromptsEnabled = "1"
	progressInterval    = 100 * time.Millisecond
	statusRunning       = "running"
	statusDone          = "done"
	statusFailed        = "failed"
	backInput           = ":back"
	backHint            = " (type :back to go back)"
	backKey             = "shift+tab"
	maxSelectHeight     = 12
	defaultAliasOption  = "default"
	customAliasOption   = "custom"
	createOption        = "create"
	cancelOption        = "cancel"
	createPrompt        = "Create the project?"
	createLabel         = "Create"
	cancelLabel         = "Cancel"
	yesLabel            = "Yes"
	noLabel             = "No"
)

const (
	stackPrompt          = "Tech stack"
	languagePrompt       = "Language"
	packageManagerPrompt = "Package manager"
	linterPrompt         = "Linter"
	aliasPrompt          = "Import alias"
	databasePrompt       = "Database"
	hostingPrompt        = "Hosting"
	deploymentPrompt     = "Vercel deployment"
	compilerPrompt       = "Enable React Compiler?"
	tailwindPrompt       = "Include Tailwind CSS?"
	sourcePrompt         = "Put app code in src/?"
	cachePrompt          = "Enable Cache Components?"
	namePrompt           = "Project name"
	customAliasPrompt    = "Custom import alias"
	hostingNamePrompt    = "Project name for Vercel"
	organizationPrompt   = "Supabase organization"
	regionPrompt         = "Supabase project region"
	teamPrompt           = "Vercel team"
	differentNamePrompt  = "Choose a different project name"
)

const (
	Usage = "crake init [<name>] [--debug]"
)

const (
	signInLabel              = "Sign in with your browser"
	cancelSetupLabel         = "Cancel setup"
	supabaseSignInPrompt     = "Supabase sign-in"
	vercelSignInPrompt       = "Vercel sign-in"
	unfinishedPrompt         = "Unfinished project"
	recoveryPrompt           = "What would you like to do?"
	resumePrompt             = "Continue this setup?"
	retrySetupLabel          = "Retry setup"
	finishWithoutDeployLabel = "Finish without deploying"
	cleanupLabel             = "Delete recorded cloud resources"
	providerChoiceFormat     = "%s (%s)"
	selectedMark             = "●"
	unselectedMark           = "○"
)
