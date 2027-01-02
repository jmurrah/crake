package supabase

import "regexp"

var (
	projectStatusValue = regexp.MustCompile("^[A-Z_]{1,40}$")
	apiKeyID           = regexp.MustCompile("^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$")
	projectRef         = regexp.MustCompile("^[a-z]{20}$")
	keyValue           = regexp.MustCompile("^sb_publishable_[A-Za-z0-9_-]+$")
)

func ValidRef(ref string) bool {
	return projectRef.MatchString(ref)
}

func ValidPublishableKey(key string) bool {
	return keyValue.MatchString(key)
}
