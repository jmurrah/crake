package vercel

type apiFailure struct{ code string }

// UnresolvedDeployment means scoped inventory did not confirm the recorded attempt.
type UnresolvedDeployment struct{ Attempt string }

type ProductionResult struct {
	URL    string
	Failed bool
}

type project struct {
	ID, Name, AccountID string
}

type projectPage struct {
	Projects   []project
	Pagination struct{ Next int64 }
}

type productionEnv struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Target string `json:"target"`
	Type   string `json:"type"`
}

// Session uses supported Vercel CLI authentication without reading its credential store.
type Session struct {
	path  string
	token string
}

type Team struct {
	ID, Slug, Name string
}

type Target struct {
	Team    string
	Project string
}

type deployment struct {
	ID           string            `json:"uid"`
	Project      string            `json:"projectId"`
	Target       string            `json:"target"`
	State        string            `json:"readyState"`
	CustomTarget *struct{}         `json:"customEnvironment"`
	Meta         map[string]string `json:"meta"`
}

type deploymentList struct {
	Deployments []deployment
	Pagination  struct{ Next *int64 }
}

type projectCollection projectPage

type projectCreateRequest struct {
	Name                 string          `json:"name"`
	Framework            string          `json:"framework"`
	EnvironmentVariables []productionEnv `json:"environmentVariables,omitempty"`
}

type deploymentAliases struct {
	Aliases []struct{ Alias, Redirect string }
}

type apiEnvelope struct {
	Status, Reason string
	Error          struct{ Code string }
}

type userAccount struct {
	User struct{ Username string }
}

type teamPage struct {
	Teams      []Team
	Pagination struct{ Next int64 }
}
