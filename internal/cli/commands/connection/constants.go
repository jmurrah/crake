package connection

import "time"

const (
	ProjectFlag   = "--project"
	OfflineFlag   = "--offline"
	statusTimeout = time.Minute
)

const Usage = "crake connections [<connection>] [--project <name>] [--offline]"
