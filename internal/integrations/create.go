package integrations

func (e *CreateRejected) Error() string { return e.Cause.Error() }
func (e *CreateRejected) Unwrap() error { return e.Cause }
