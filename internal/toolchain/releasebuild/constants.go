package main

const assetsDirectory = "internal/toolchain/release_assets"

const (
	assetsDirMode  = 0o700
	targetOSFlag   = "os"
	targetArchFlag = "arch"
	outputFlag     = "output"
	goOSEnv        = "GOOS"
	goArchEnv      = "GOARCH"
	cgoEnv         = "CGO_ENABLED"
)
