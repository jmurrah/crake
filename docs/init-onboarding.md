# Guided init

Guided init creates a new Next.js app and optional new Supabase and Vercel projects. Release downloads carry both pinned provider CLIs and prepare them offline as needed. Crake uses the developer's authenticated provider access to discover where each project can be created.

## Implemented order

1. **Choose the app and services.** Enter a project name, select Next.js, choose a database, then choose hosting. Both service menus default to None. Move the selected dot with the arrow keys and press Enter. The provider choices show when sign-in will be checked. This step runs entirely inside Crake.
2. **Connect selected providers and discover targets.** Choose **Sign in with Supabase**, complete the native CLI browser flow, and return to setup. Crake uses that sign-in for this setup run and lists the organizations it can access. A scoped personal access token works through the masked prompt or `SUPABASE_ACCESS_TOKEN`. The project publishable key shown by the dashboard's **Connect** panel configures the app. The [account token page](https://supabase.com/dashboard/account/tokens) and [token permissions guide](https://supabase.com/docs/guides/platform/personal-access-tokens) cover credentials for provisioning. For Vercel, Crake checks the native CLI session or `VERCEL_TOKEN`. If needed, choose **Sign in with Vercel** and finish the provider's browser flow. Crake returns to setup and lists teams visible to that account. [Vercel CLI sign-in](https://vercel.com/docs/cli/login)
3. **Choose the setup for each provider.** After selecting an organization or team, choose **Create and configure now**, **Create only**, or **Skip this provider**. Supabase then offers the regions available to the selected organization. When Crake configures Vercel, the first Production deployment is a separate choice and defaults to **Deploy to Production**. Choose **Skip for now** if you want to publish later.
4. **Review.** Check the exact local path, provider scopes, configuration choices, and deployment action before Crake creates anything. A matching provider project name triggers a prompt to choose another name. Review the provider plans for charges. Crake generates the Supabase database password for the create request. To use a password you manage yourself, supply `SUPABASE_DB_PASSWORD` before starting.
5. **Scaffold, create, and configure as selected.** Crake runs the official Next.js initializer and creates the chosen cloud projects. Supabase configuration waits for the database and REST service, writes the public app settings and smoke route, and checks a synthetic fixture through the Data API. If Crake configures both providers, it also sets the public Supabase URL and publishable key in Vercel Production. If the user chooses to deploy, Crake waits for the exact Production attempt and checks the deployed `/api/smoke` route when the database was configured.
6. **Save and report.** Crake reports the provider project IDs. It saves configured bindings under `connections` and projects awaiting manual configuration under `resources` in `platform.yaml`. When a deployment was selected, it shows the verified Production alias. The manifest contains provider names, organization or team IDs, and project IDs. Credentials, sign-in identities, and runtime configuration values are excluded. The local app path is printed on stdout. If the selected team protects Production domains, use an existing project bypass secret with `VERCEL_AUTOMATION_BYPASS_SECRET` for the smoke check. [Vercel Deployment Protection](https://vercel.com/docs/deployment-protection) · [Protection bypass for automation](https://vercel.com/docs/deployment-protection/methods-to-bypass-deployment-protection/protection-bypass-automation)

Crake owns the supported choices and configuration defaults. The [local provider references](../internal/toolchain/reference/README.md) document the pinned interfaces used to implement and verify them. The current resource choices are a Supabase database project and a Vercel hosting project. Adoption of existing provider projects is planned in the [roadmap](../ROADMAP.md#next-proposed-changes).

Use the [Crake quick start](../README.md#guided-init). Guided sign-in uses the bundled provider CLIs. Use `CRAKE_PLAIN_PROMPTS=1` for numbered prompts. [Managed tools and offline docs](../README.md#managed-tools-and-offline-docs)

## Retry and cleanup

An interrupted or failed setup leaves a receipt named `.<app>.crake-init.json` beside the app. It records the selected scope, setup choices, confirmed project IDs and any deployment attempt. Token and password values stay out of the receipt. The default is **Stop and keep resources**. Choose **Retry failed step** or resume from the directory where you started init.

~~~sh
crake init my-app --resume
~~~

[Crake guided init quick start](../README.md#guided-init)

A retry reuses projects by recorded ID. A terminal Vercel build failure lets the user submit a new build to the same project. If submission had an unclear result, retry checks for the same deployment attempt. If a project create response did not confirm ownership, Crake reads the scoped project inventory first. When the project is absent, check the provider dashboard before authorizing another request. If a matching name appears without a confirmed ID from the create response, resolve it in the provider dashboard and keep the receipt for reference. A stale lock named `.<app>.crake-init.json.lock` can be removed after verifying the previous Crake process has exited.

Production deployment reconciliation reads the selected Vercel project's deployment pages and matches the saved attempt metadata. A ready deployment from an earlier init attempt can complete on resume without another deployment submission.

**Stop and delete recorded resources** shows exact confirmed projects and the owned local app path, warns that deletion includes database data, deployments and local edits, and asks for explicit confirmation. Cleanup uses the recorded provider IDs and scope. Crake reports each completed removal and keeps the receipt if cleanup is interrupted or ownership remains unresolved. If a partial local scaffold is verified as owned, retrying it also requires explicit confirmation before removing the partial files.

## Implementation and verification record

The implementation added the local wizard and terminal detection first, then provider discovery and creation, then deployment, recovery and cleanup. The repository's credential-free tests cover the two-provider workflow with stand-ins, retry after a failed Vercel build, uncertain Supabase creation, and cleanup of recorded targets while preserving unowned local files. macOS terminal trials exercised arrow-key selection, review-before-execution, the local cleanup warning and confirmation, and the real Next.js 16.5.3 initializer with both providers skipped. Vercel CLI 69.12.0 was exercised against a local API fixture. The Windows amd64 binary cross-built successfully. Live provider provisioning, browser sign-in, and Windows terminal interaction remain acceptance trials. See [development and verification](development-and-verification.md#guided-init-verification).

The follow-up added per-provider configuration choices and a separate Production deployment choice. Regression tests resume a saved create-only or configure-without-deploy plan and verify the recorded IDs, generated files, and provider calls. A macOS terminal trial with a Vercel stand-in exercised create-only, configure without deployment, and explicit Production deployment.

The release bundle now carries the pinned provider executables. A first Vercel Production deployment is selected by default when Crake configures hosting. Guided Supabase provisioning generates its database password by default. Regression tests verify that the manifest excludes provider tokens, passwords and the app key.
