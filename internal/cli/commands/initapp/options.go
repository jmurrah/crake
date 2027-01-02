package initapp

import (
	"charm.land/huh/v2"
	"github.com/jmurrah/crake/internal/scaffold/frameworks/nextjs"
	"github.com/jmurrah/crake/internal/workflows/initproject"
)

var (
	stackOptions = []huh.Option[string]{
		huh.NewOption("Next.js", nextOption),
	}
	languageOptions = []huh.Option[string]{
		huh.NewOption("TypeScript", nextjs.TypeScript),
		huh.NewOption("JavaScript", nextjs.JavaScript),
	}
	packageManagerOptions = []huh.Option[string]{
		huh.NewOption("npm", nextjs.NPM),
		huh.NewOption("pnpm", nextjs.PNPM),
		huh.NewOption("Yarn", nextjs.Yarn),
		huh.NewOption("Bun", nextjs.Bun),
	}
	linterOptions = []huh.Option[string]{
		huh.NewOption("ESLint", nextjs.ESLint),
		huh.NewOption("Biome", nextjs.Biome),
		huh.NewOption("None", nextjs.NoLinter),
	}
	aliasOptions = []huh.Option[string]{
		huh.NewOption(nextjs.DefaultImportAlias, defaultAliasOption),
		huh.NewOption("Custom alias", customAliasOption),
	}
	databaseOptions = []huh.Option[string]{
		huh.NewOption("None", noneOption),
		huh.NewOption("Supabase", supabaseOption),
	}
	hostingOptions = []huh.Option[string]{
		huh.NewOption("None", noneOption),
		huh.NewOption("Vercel", vercelOption),
	}
	deploymentOptions = []huh.Option[string]{
		huh.NewOption("Deploy to Production", deployNow),
		huh.NewOption("Deploy manually later", skipDeployment),
	}
)

var stageLabels = map[initproject.Stage]progressLine{
	initproject.AppStage:            {label: "Create Next.js app", doneLabel: "Created Next.js app"},
	initproject.DatabaseStage:       {label: "Create Supabase project", doneLabel: "Created Supabase project"},
	initproject.DatabaseConfigStage: {label: "Connect Supabase", doneLabel: "Connected Supabase"},
	initproject.HostingStage:        {label: "Connect Vercel project", doneLabel: "Connected Vercel project"},
	initproject.DeploymentStage:     {label: "Deploy to Vercel Production", doneLabel: "Deployed to Vercel Production"},
}

var (
	supabaseSignInOptions = []huh.Option[string]{
		huh.NewOption(signInLabel, signInOption),
		huh.NewOption("Use a personal access token", tokenOption),
	}
	vercelSignInOptions = []huh.Option[string]{
		huh.NewOption(signInLabel, signInOption),
		huh.NewOption("Use an access token", tokenOption),
		huh.NewOption("Check sign-in again", retryOption),
		huh.NewOption(cancelSetupLabel, keepOption),
	}
	unfinishedOptions = []huh.Option[string]{
		huh.NewOption("Continue setup", retryOption),
		huh.NewOption("Review cloud cleanup", cleanupOption),
		huh.NewOption(cancelLabel, keepOption),
	}
	reviewOptions = []huh.Option[string]{
		huh.NewOption(createLabel, createOption),
		huh.NewOption(cancelLabel, cancelOption),
	}
	toggleOptions = []huh.Option[bool]{
		huh.NewOption(yesLabel, true),
		huh.NewOption(noLabel, false),
	}
)
