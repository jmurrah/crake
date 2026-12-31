package integrations

// CreateRejected means the provider rejected a create request before accepting it.
type CreateRejected struct{ Cause error }

func (e *CreateRejected) Error() string { return e.Cause.Error() }
func (e *CreateRejected) Unwrap() error { return e.Cause }
