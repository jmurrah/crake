package toolchain

import "time"

const (
	referenceDir         = "reference"
	docsDir              = "docs"
	compressedDocsSuffix = ".gz"
)

const (
	installTimeout   = 5 * time.Minute
	versionTimeout   = 15 * time.Second
	maxArchiveBytes  = 256 << 20
	maxExpandedBytes = 512 << 20
)

const (
	Supabase = "supabase"
	Vercel   = "vercel"

	CacheEnv     = "CRAKE_CACHE_DIR"
	cacheName    = "crake"
	toolsDir     = "tools"
	SetupCommand = "crake tools setup"
	SetupDocs    = "https://github.com/jmurrah/crake/blob/main/README.md#managed-tools-and-offline-docs"
)

const (
	privateDirMode     = 0o700
	privateFileMode    = 0o600
	executableMode     = 0o700
	executableBits     = 0o111
	digestPrefixLength = 16
	checksumFile       = "SHA256SUMS"
	toolPinsFile       = "tools.json"
	docsTempPrefix     = ".export-"
	installTempPrefix  = ".install-"
	releaseArchiveFile = "release.tar.gz"
	versionFlag        = "--version"
)
