package connections

const (
	manifestFile     = "platform.yaml"
	manifestVersion  = 1
	maxManifestBytes = 128 * 1024
)

const (
	Configured       State = "Configured"
	Verified         State = "Verified"
	NeedsCredentials State = "Needs credentials"
	NeedsAccess      State = "Access denied"
	Unsupported      State = "Unsupported"
	Failed           State = "Failed"
	Invalid          State = "Invalid"
	Attention        State = "Needs attention"
)
