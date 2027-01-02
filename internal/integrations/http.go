package integrations

import "fmt"

func (e *AccessDenied) Error() string {
	return fmt.Sprintf("%s %s: HTTP %d", e.Provider, e.Operation, e.Status)
}
