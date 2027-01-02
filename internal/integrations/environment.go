package integrations

import "strings"

// IsProviderEnvironment identifies provider settings that must not be inherited
// by framework subprocesses or subprocesses for another provider.
func IsProviderEnvironment(entry string) bool {
	name, _, _ := strings.Cut(entry, "=")
	name = strings.ToUpper(name)
	return strings.HasPrefix(name, SupabaseEnvPrefix) || strings.HasPrefix(name, VercelEnvPrefix)
}
