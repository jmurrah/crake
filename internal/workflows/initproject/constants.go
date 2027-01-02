package initproject

const (
	AppStage            Stage = "app"
	DatabaseStage       Stage = "database"
	DatabaseConfigStage Stage = "database-config"
	HostingStage        Stage = "hosting"
	DeploymentStage     Stage = "deployment"
)

const (
	receiptSuffix = ".crake-init.json"
	lockSuffix    = ".lock"
	ownerFile     = ".crake-init-owner"
)

const (
	pendingDatabase = "Supabase"
	pendingHosting  = "Vercel"
)

const (
	receiptDirMode    = 0o755
	receiptFileMode   = 0o600
	maxReceiptBytes   = 64 * 1024
	receiptTempPrefix = ".crake-init-"
)
