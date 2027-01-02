package integrations

const (
	SupabaseEnvPrefix         = "SUPABASE_"
	VercelEnvPrefix           = "VERCEL_"
	NoCurrentDirExecutableEnv = "NoDefaultCurrentDirectoryInExePath=1"
	SupabaseTelemetryEnv      = "SUPABASE_TELEMETRY_DISABLED"
	SupabaseTelemetryOff      = SupabaseTelemetryEnv + "=1"
	VercelTelemetryOff        = "VERCEL_TELEMETRY_DISABLED=1"
	NextSupabaseURLEnv        = "NEXT_PUBLIC_SUPABASE_URL"
	NextSupabaseKeyEnv        = "NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY"
)

const AttemptIDBytes = 16
