package vercel

type Target struct {
	Team    string
	Project string
}

func (t Target) Valid() bool {
	return teamID.MatchString(t.Team) && projectID.MatchString(t.Project)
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
