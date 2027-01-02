// Package command defines the small contract shared by Crake's CLI handlers.
package command

func (e UsageError) Error() string {
	return string(e)
}
