package scaffold

import "regexp"

var (
	projectName       = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")
	windowsDeviceName = regexp.MustCompile("^(con|prn|aux|nul|com[1-9]|lpt[1-9])$")
)
