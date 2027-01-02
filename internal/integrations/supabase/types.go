package supabase

import "net/http"

type Organization struct {
	Name string
	Slug string
}

type Region struct {
	Name string
	Code string
}

type Client struct {
	token string
	url   string
	http  *http.Client
}

type regionInventory struct {
	All struct{ Specific []Region }
}

type projectInventory struct {
	Projects   []struct{ Name string }
	Pagination *struct{ Count, Offset int }
}

type projectIdentity struct {
	Ref          string
	Organization string `json:"organization_slug"`
}

type projectCreateResult struct {
	Ref string
}

type projectStatusResult struct {
	Ref          string
	Organization string `json:"organization_slug"`
	Status       string
}

type accountProfile struct {
	Email string `json:"primary_email"`
}

type serviceHealth struct {
	Name    string
	Status  string
	Healthy bool
}

type apiKey struct {
	ID   string
	Type string
	Key  string `json:"api_key"`
}
