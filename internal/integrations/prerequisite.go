package integrations

import (
	"fmt"
	"strings"
)

func (e *InstallRequired) Error() string {
	return fmt.Sprintf("%s. %s: %s (%s)", e.Title, e.Action, strings.Join(e.Commands, " && "), e.Docs)
}
