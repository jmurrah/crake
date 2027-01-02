package connections

import "context"

type Connection struct {
	Provider  string `yaml:"provider"`
	ProjectID string `yaml:"project_id"`
	Account   string `yaml:"account"`
}

type NamedConnection struct {
	Name string
	Connection
	Problem string
}

type projectIdentity struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
}

type manifest struct {
	Version     int                   `yaml:"version"`
	Project     projectIdentity       `yaml:"project"`
	Connections map[string]Connection `yaml:"connections"`
}

type State string

type Result struct {
	NamedConnection
	State  State
	Detail string
}

type verifier struct {
	authEnv  string
	validate func(Connection) string
	check    func(context.Context, Connection, string) (State, string, error)
}
