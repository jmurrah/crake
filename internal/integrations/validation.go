package integrations

import "regexp"

var attemptIDPattern = regexp.MustCompile(`^[a-f0-9]+$`)

// ValidAttemptID recognizes the lowercase hexadecimal identifier used by recorded attempts.
func ValidAttemptID(value string) bool {
	return len(value) == AttemptIDBytes*2 && attemptIDPattern.MatchString(value)
}
