package vercel

import (
	"regexp"
	"time"
)

const (
	TokenEnv   = "VERCEL_TOKEN"
	TeamEnv    = "VERCEL_ORG_ID"
	ProjectEnv = "VERCEL_PROJECT_ID"
	BypassEnv  = "VERCEL_AUTOMATION_BYPASS_SECRET"

	apiURL         = "https://api.vercel.com"
	deploymentsAPI = "/v7/deployments"
	attemptMeta    = "crakeAttempt"
	databaseMeta   = "crakeSupabaseRef"
	previewTarget  = "preview"
	readyState     = "READY"
	requestTimeout = 20 * time.Second
	readyTimeout   = 5 * time.Minute
	submitTimeout  = 5 * time.Minute
	pollInterval   = 2 * time.Second
	smokePath      = "/api/smoke"
	smokeMessage   = "crake-ready"
)

var (
	projectName       = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,99}$")
	apiErrorCode      = regexp.MustCompile("^[a-z0-9_]{1,64}$")
	teamID            = regexp.MustCompile("^team_[A-Za-z0-9]+$")
	projectID         = regexp.MustCompile("^prj_[A-Za-z0-9]+$")
	deploymentAttempt = regexp.MustCompile("^[a-f0-9]{32}$")
	deploymentID      = regexp.MustCompile("^dpl_[A-Za-z0-9]+$")
	previewHost       = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}\\.vercel\\.app$")
)
