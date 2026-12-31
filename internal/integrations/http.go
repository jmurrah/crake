package integrations

import "fmt"

// AccessDenied indicates a provider rejected the supplied credentials or scope.
type AccessDenied struct {
	Provider  string
	Operation string
	Status    int
}

func (e *AccessDenied) Error() string {
	return fmt.Sprintf("%s %s: HTTP %d", e.Provider, e.Operation, e.Status)
}
