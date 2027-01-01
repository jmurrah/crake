package supabase

import (
	"regexp"
	"time"
)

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
	activeHealthy  = "ACTIVE_HEALTHY"
	apiKeysPath    = "/api-keys"
	pollInterval   = 2 * time.Second
	readyTimeout   = 3 * time.Minute
	requestTimeout = 30 * time.Second
)

var (
	projectStatusValue = regexp.MustCompile("^[A-Z_]{1,40}$")
	apiKeyID           = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$")
	projectRef         = regexp.MustCompile("^[a-z]{20}$")
	keyValue           = regexp.MustCompile("^sb_publishable_[A-Za-z0-9_-]+$")
)
