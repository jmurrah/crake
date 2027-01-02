package nextjs

// DefaultConfig follows the upstream recommended settings.
func DefaultConfig() Config {
	return Config{
		Language: TypeScript, PackageManager: NPM, Linter: ESLint,
		Tailwind: true, CacheComponents: true, ImportAlias: DefaultImportAlias,
	}
}
