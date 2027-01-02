package nextjs

import (
	"context"
	"io"
)

// Config contains the choices passed to create-next-app.
type Config struct {
	Language        string
	PackageManager  string
	Linter          string
	ReactCompiler   bool
	Tailwind        bool
	SourceDirectory bool
	CacheComponents bool
	ImportAlias     string
}

// InstallOutput controls how the caller presents the installer and its output.
type InstallOutput struct {
	Log io.Writer
	Run func(ctx context.Context, label string, work func(context.Context) (string, error)) error
}

type packageManifest struct{ Version string }

type booleanOption struct {
	flag string
	on   bool
}
