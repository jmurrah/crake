// Package command defines the small contract shared by Crake's CLI handlers.
package command

const (
	ResumeFlag = "--resume"
	CheckFlag  = "--check"
	DebugFlag  = "--debug"
)

// UsageError marks an invalid argument list.
type UsageError string

func (e UsageError) Error() string {
	return string(e)
}
