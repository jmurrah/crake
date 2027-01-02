# Guided init

Run `crake init` or `crake init my-app` from the parent directory. [Quick start](../README.md#guided-init)

## Setup

1. Choose a project name and tech stack. Keep the framework selector even when Next.js is the only choice. Next.js uses the App Router. Choose language, package manager, linter, React Compiler, Tailwind, source directory, Cache Components and import alias. Use Shift+Tab to go back, or `:back` in numbered mode.
2. Choose a database and hosting provider. Each defaults to None. Selecting a provider creates and connects a project, without a second create/skip prompt. For Vercel, choose Production deployment (default) or manual deployment.
3. Sign in using the selected provider’s supported credential flow. Choose the Supabase organization and region and the Vercel team as applicable. Review the destination and cloud operations before confirming.
4. The [official initializer](https://nextjs.org/docs/app/api-reference/cli/create-next-app) creates the app. Crake adds its app guidance and prepares the selected SDK and generated files.
5. Provision and configure [Supabase](providers/supabase.md) when selected, then [Vercel](providers/vercel.md). Complete the requested deployment before recording the final [connection manifest](project-model.md#connections).

Provider pages own the exact authentication methods, defaults, generated files, readiness checks and verification limits.

## Retry and cleanup

Local-only setup has no recovery record. If scaffolding or SDK installation fails, inspect any files left behind before choosing a fresh destination.

Cloud recovery begins after local preparation. Run guided init with the same name from the original directory. Confirm the recorded targets before continuing. Any account with the required scoped access can continue. Keep the temporary `.<name>.crake-init.json` record beside the app and its `.crake-init-owner` marker in place. If a lock remains after an abrupt exit, verify that no setup is running before removing the lock.

Crake reuses confirmed resource IDs. If a create or upload is uncertain, check the provider dashboard before authorizing a retry. A matching name alone cannot prove ownership. After a deployment failure, retry or finish with the hosting project connected. See [Vercel recovery](providers/vercel.md) for deployment-specific behavior.

If a create remains uncertain, inspect the exact account and project in the provider dashboard. If no project was created, confirm that in the retry prompt. If a project exists but ownership is unknown, Crake cannot adopt or delete it. Resolve it manually with the provider; if abandoning setup, account for every recorded and uncertain cloud resource before removing the temporary record and marker. Then choose a fresh app name. Never remove the record merely to bypass a blocked retry.

Cleanup requires confirmation and removes only recorded cloud projects, including their data and deployments. Application code, local settings and edits remain. Crake removes the setup record before removing its ownership marker. If an interruption leaves only the marker after completion, it is safe to remove that marker once you have confirmed setup or cloud cleanup has finished.
