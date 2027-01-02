package integrations

// CreateRejected means the provider rejected a create request before accepting it.
type CreateRejected struct{ Cause error }

// AccessDenied indicates a provider rejected the supplied credentials or scope.
type AccessDenied struct {
	Provider  string
	Operation string
	Status    int
}

// InstallRequired describes an external tool the user must install or update.
type InstallRequired struct {
	Title        string
	Action       string
	Commands     []string
	Docs         string
	Instructions string
	NextCommand  string
	NextDocs     string
	Note         string
}
