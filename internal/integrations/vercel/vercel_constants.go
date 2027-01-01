package vercel

import (
	"regexp"
	"time"
)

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

var (
	projectName       = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,99}$")
	apiErrorCode      = regexp.MustCompile("^[a-z0-9_]{1,64}$")
	teamID            = regexp.MustCompile("^team_[A-Za-z0-9]+$")
	projectID         = regexp.MustCompile("^prj_[A-Za-z0-9]+$")
	deploymentAttempt = regexp.MustCompile("^[a-f0-9]{32}$")
	deploymentID      = regexp.MustCompile("^dpl_[A-Za-z0-9]+$")
	productionHost    = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}\\.vercel\\.app$")
)
