package supabase

import "time"

const (
	supabaseLogin          = "login"
	supabaseSessionPrefix  = "crake-supabase-session-"
	supabaseCredentialFile = "access-token"

	PersonalAccessTokensURL = "https://supabase.com/dashboard/account/tokens"
	AccessTokenEnv          = "SUPABASE_ACCESS_TOKEN"
	PasswordEnv             = "SUPABASE_DB_PASSWORD"

	managementURL  = "https://api.supabase.com"
	projectPath    = "/v1/projects"
	profilePath    = "/v1/profile"
	healthPath     = "/health?services=db,rest"
	ActiveHealthy  = "ACTIVE_HEALTHY"
	apiKeysPath    = "/api-keys"
	pollInterval   = 2 * time.Second
	readyTimeout   = 3 * time.Minute
	requestTimeout = 30 * time.Second
)

const (
	organizationsPath        = "/v1/organizations"
	regionsPath              = "/available-regions?organization_slug="
	organizationProjectsPath = "/projects"
	dashboardURL             = "https://supabase.com/dashboard/project/"
	projectURLSuffix         = ".supabase.co"
	projectPageSize          = "50"
	publishableKeyType       = "publishable"
	dbService                = "db"
	restService              = "rest"
)

const (
	supabaseHomeEnv     = "SUPABASE_HOME"
	supabaseProfileEnv  = "SUPABASE_PROFILE"
	noKeyringAssignment = "SUPABASE_NO_KEYRING=1"
	loginProfile        = "supabase"
	loginAgentFlag      = "--agent=no"
	loginProfileFlag    = "--profile"
	publishablePrefix   = "sb_publishable_"
	secretPrefix        = "sb_secret_"
)
