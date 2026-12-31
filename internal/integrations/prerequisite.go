package integrations

import (
	"fmt"
	"strings"
)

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

func (e *InstallRequired) Error() string {
	return fmt.Sprintf("%s. %s: %s (%s)", e.Title, e.Action, strings.Join(e.Commands, " && "), e.Docs)
}
