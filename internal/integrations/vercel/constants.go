package vercel

import "time"

const (
	TokenEnv = "VERCEL_TOKEN"

	productionTarget = "production"
	teamsAPI         = "/v2/teams"
	projectsAPI      = "/v9/projects"
	projectListAPI   = "/v10/projects"
	projectCreateAPI = "/v11/projects"

	deploymentsAPI = "/v7/deployments"
	attemptMeta    = "crakeAttempt"
	readyState     = "READY"
	requestTimeout = 20 * time.Second
	readyTimeout   = 5 * time.Minute
	submitTimeout  = 5 * time.Minute
	pollInterval   = 2 * time.Second
)

const (
	loginRequiredCode    = "login_required"
	unauthorizedCode     = "unauthorized"
	notAuthorizedCode    = "not_authorized"
	forbiddenCode        = "forbidden"
	dashboardURL         = "https://vercel.com/"
	userAPI              = "/v2/user"
	deploymentAliasesAPI = "/v2/deployments/"
	deploymentPageSize   = "100"
	errorState           = "ERROR"
	canceledState        = "CANCELED"
	buildingState        = "BUILDING"
	initializingState    = "INITIALIZING"
	queuedState          = "QUEUED"
)

const (
	nextFramework          = "nextjs"
	plainEnvType           = "plain"
	apiCommand             = "api"
	deployCommand          = "deploy"
	loginCommand           = "login"
	scopeFlag              = "--scope"
	noRetryFlag            = "--no-retry"
	rawFlag                = "--raw"
	methodFlag             = "-X"
	inputFlag              = "--input"
	confirmNameFlag        = "--confirm-name"
	yesFlag                = "--yes"
	projectFlag            = "--project"
	prodFlag               = "--prod"
	noWaitFlag             = "--no-wait"
	forceFlag              = "--force"
	metaFlag               = "--meta"
	ciEnvPrefix            = "CI="
	ciEnabled              = ciEnvPrefix + "1"
	badRequestCode         = "bad_request"
	conflictCode           = "conflict"
	projectExistsCode      = "project_already_exists"
	invalidProjectNameCode = "invalid_project_name"
)

const invalidProductionAttemptMessage = "invalid Vercel production target or deployment attempt"
