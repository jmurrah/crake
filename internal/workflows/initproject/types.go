package initproject

import (
	supabaseapi "github.com/jmurrah/crake/internal/integrations/supabase"
	"github.com/jmurrah/crake/internal/integrations/vercel"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
)

type Setup struct {
	Root             string
	Database         *supabaseapi.Client
	DatabasePassword string
	Hosting          *vercel.Session
	Install          nextjs.InstallOutput
	Progress         func(string)
	Stage            func(Stage, func() error) error
}

// Stage identifies a user-visible part of guided project creation.
type Stage string

// UnresolvedCreate reports a fresh inventory check for an unconfirmed create.
type UnresolvedCreate struct {
	Provider, Owner, Name string
	Exists                bool
}

type Plan struct {
	Name         string
	Next         nextjs.Config `json:"-"`
	Organization string        `json:",omitempty"`
	Region       string        `json:",omitempty"`
	TeamSlug     string        `json:"-"`
	Team         string        `json:",omitempty"`
	DeployNow    bool          `json:",omitempty"`
}

type State struct {
	Plan
	ID                string
	DatabaseRef       string `json:",omitempty"`
	HostingProject    string `json:",omitempty"`
	PendingCreate     string `json:",omitempty"`
	DeploymentAttempt string `json:",omitempty"`
	DeploymentURL     string `json:"-"`
	CleanupStarted    bool   `json:",omitempty"`

	destination string
	receipt     string
}
