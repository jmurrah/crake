package nextjs

func (c Config) arguments() []string {
	args := []string{appFlag, disableGitFlag, yesFlag, noAgentsFlag, noFeedbackFlag, useManagerPrefix + c.PackageManager, importAliasFlag, c.ImportAlias}
	if c.Language == JavaScript {
		args = append(args, jsFlag)
	} else {
		args = append(args, tsFlag)
	}
	switch c.Linter {
	case ESLint:
		args = append(args, eslintFlag)
	case Biome:
		args = append(args, biomeFlag)
	default:
		args = append(args, noLinterFlag)
	}
	for _, option := range []booleanOption{
		{flag: compilerOption, on: c.ReactCompiler},
		{flag: tailwindOption, on: c.Tailwind},
		{flag: sourceOption, on: c.SourceDirectory},
		{flag: cacheOption, on: c.CacheComponents},
	} {
		flag := optionPrefix + option.flag
		if !option.on {
			flag = disabledOptionPrefix + option.flag
		}
		args = append(args, flag)
	}
	return args
}

// Extension matches the language selected for the generated app.
func (c Config) Extension() string {
	if c.Language == JavaScript {
		return javascriptExtension
	}
	return typescriptExtension
}

func (c Config) managerGuide() string {
	switch c.PackageManager {
	case PNPM:
		return pnpmInstallURL
	case Yarn:
		return yarnInstallURL
	case Bun:
		return bunInstallURL
	default:
		return nodeInstallURL
	}
}
