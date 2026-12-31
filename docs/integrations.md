# Provider integrations

Provider adapters translate a narrow request into a supported CLI, SDK, or REST operation. Return the provider identity, scope, capability, and evidence. Gate writes by operation and owner. Underlying account access and authorization for the selected project are separate checks.

## Credentials and trust

| Caller | Credential and boundary |
| --- | --- |
| Developer | Git credentials for source operations and official `gh`, `vercel`, or `supabase` sessions for supported operations. Use explicit approved credentials when a separate API client needs them. |
| CI | Minimal workflow-token permissions or short-lived OIDC credentials. Release roles belong to protected release jobs. |
| Application | Host-managed secrets or workload identity scoped to its environment and runtime operation. Public web config can include the Supabase URL and publishable key. |
| Reader, tester, or repair worker | Limited provider reads, an isolated test identity, and short-lived job credentials. A separate publisher can use a GitHub App installation token for the approved repositories. |
| Model adapter | User-selected provider credential or approved local endpoint. Pass redacted excerpts and scoped tool results. Direct shell, raw credentials, cloud SDK and release authority stay outside the model. |

Report the account and target before private reads. Handle expiry and record which credential source authenticated. Use supported session interfaces and account for any plaintext fallback. Exclude secrets from arguments, child environments without a need, generated files, Git, cached output and model input. Separate secret setup from ordinary discovery. Review the destination, purpose, and permissions, use environment-specific secret settings, and verify new credentials and consumers before revoking old values. [GitHub CLI login](https://cli.github.com/manual/gh_auth_login) · [GitHub OIDC](https://docs.github.com/en/actions/concepts/security/openid-connect) · [GitHub Actions secrets](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets)

## Next.js

Use official `create-next-app` for an App Router app with TypeScript and npm. Give the initializer responsibility for dependency versions, lockfile, ignore rules, and files it generates. Crake validates the path and prerequisites, reserves a fresh destination, reports failures, and adds only the files necessary for the requested integration. Generated files become developer-owned. The standard Next.js dev server and package scripts remain the app entry points. [Next.js installation](https://nextjs.org/docs/app/getting-started/installation) · [create-next-app](https://nextjs.org/docs/app/api-reference/cli/create-next-app)

## Supabase

- **Account and scope.** `crake init --check` checks the explicit Management API token when present, otherwise a saved CLI session via `supabase whoami`. Guided init offers the pinned CLI browser flow and verifies the resulting account through the Management API. The provider CLI writes the newly issued token into a private temporary directory for this run. Crake reads it, removes the file, and uses the credential in memory for setup. Developers can also enter a scoped personal access token in the masked prompt or supply `SUPABASE_ACCESS_TOKEN`. It reads the selected identity’s organizations and available regions before asking to provision. The non-interactive workflow uses the environment token. `crake connections` verifies the selected project with its declared credential. Account checks establish identity. The project operations establish their own permissions. Keep the database password separate from both credentials and pass it only to the create operation. [Supabase CLI](https://supabase.com/docs/reference/cli/introduction) · [Personal access token scopes](https://supabase.com/docs/guides/platform/personal-access-tokens)
- **Create and resume.** Confirm organization, region, scope, and applicable cost. The Management API creates the project and returns the project ref. Write `.crake-supabase-ref` before waiting for the database and REST services. The migration history and stable idempotency key let Crake recover when the migration response is lost. Resume with the recorded ref. If recording failed, recover with a ref verified against the organization and app name. Check existing generated files and hosted migration history before applying the fixture migration. Reconcile an uncertain create with the provider before another create. [Supabase for Platforms](https://supabase.com/docs/guides/integrations/supabase-for-platforms) · [Create project API](https://supabase.com/docs/reference/api/v1-create-a-project) · [Migration history](https://supabase.com/docs/guides/deployment/database-migrations)
- **App access.** Retrieve only the publishable key value and wire it with the project URL into `.env.local`. The smoke migration grants anonymous SELECT and restricts it to a synthetic row with RLS. The app's `/api/smoke` handler performs the narrow REST read and Crake checks the Data API separately before returning success. Test write denial when changing the access rules. For a feature requiring typed queries or Supabase Auth, use `@supabase/supabase-js` with generated database types or approved app credentials as applicable. [Data API](https://supabase.com/docs/guides/api) · [API keys](https://supabase.com/docs/guides/getting-started/api-keys) · [Row policies](https://supabase.com/docs/guides/database/postgres/row-level-security) · [Generate types](https://supabase.com/docs/guides/api/rest/generating-types)
- **Existing projects.** Use official CLI project listing or scoped Management API reads for organization, project ref, and endpoints. Report inventory, service health, metadata, migration history, and app-role operations separately. Observe reviewed SQL and generated types first. Request read-only catalog access only when necessary. A console schema edit can leave migration history unchanged. Exercise the actual application operation and a denial case under representative roles. Prefer local Supabase and isolated test users for database tests. Review paid Preview branching and production separation before using a hosted write fixture. [Management API](https://supabase.com/docs/reference/api/introduction) · [Local Supabase](https://supabase.com/docs/guides/local-development)

## Vercel

Guided init uses native Vercel CLI sign-in or `VERCEL_TOKEN` for its authenticated CLI API requests. After team discovery and review it creates an explicitly scoped project. App configuration and first Production deployment are separately selected. When both providers are configured, the Vercel project receives the app’s public Supabase settings in Production. It reconciles ambiguous submissions with attempt metadata and verifies the database smoke route when the database was configured and the deployment was selected. [Authenticated CLI API](https://vercel.com/docs/cli/api) · [Deployment CLI](https://vercel.com/docs/cli/deploy) · [Crake guided init](init-onboarding.md)


For the first Preview workflow, the operator selects an existing disposable team project with a ready Production baseline. Vercel assigns the first deployment to Production. Crake checks the baseline through the deployment listing API before delegating source upload to `vercel deploy --target preview`. The explicit team and project IDs scope both operations. The build and runtime overrides contain only the app's public Supabase URL and publishable key. [Vercel Deployments](https://vercel.com/docs/deployments) · [Deploy CLI](https://vercel.com/docs/cli/deploy) · [List deployments](https://vercel.com/docs/rest-api/deployments/list-deployments)

Before upload, reserve the attempt locally with its team, project, and Supabase ref. Tag the build with the attempt and Supabase ref. Resume queries that exact attempt, rejects ambiguous or non-Preview results, records the ready deployment ID, and probes its generated URL. A protected route can use an existing bypass secret for that HTTP request. Inspect uncertain or terminal submissions in the dashboard. [Deployment lookup](https://vercel.com/docs/rest-api/deployments/get-a-deployment-by-id-or-url) · [Protection bypass for automation](https://vercel.com/docs/deployment-protection/methods-to-bypass-deployment-protection/protection-bypass-automation)

For an existing project, delegate sign-in to `vercel login` and use machine-readable inspection or a separately authorized REST credential. Require the team and project ID, identify root and repository linkage, and resolve the deployment ID or URL, source revision, readiness and target class. Distinguish the candidate build from the one receiving traffic. A deployment without source metadata has an unresolved provenance gap. Check Git author eligibility and protection rules before deployment. Runtime settings belong to the named Vercel environment and a new deployment applies changes. For write-only variables, report presence only where the provider exposes it. [Vercel login](https://vercel.com/docs/cli/login) · [Inspect](https://vercel.com/docs/cli/inspect) · [Deployment lookup](https://vercel.com/docs/rest-api/deployments/get-a-deployment-by-id-or-url) · [Source metadata](https://vercel.com/docs/environment-variables/system-environment-variables) · [Promotion](https://vercel.com/docs/deployments/promoting-a-deployment)

## Git and GitHub

Git owns the checkout, branches, revision, and diff. Use authenticated `gh api` for selected GitHub reads and follow pagination. Resolve repository identity after a fork or transfer and keep clean experiment worktrees separate from the developer's checkout. A worktree shares host authority, so run untrusted code in an isolated environment.

Render a local report with exact revisions, coverage and blockers. Authorized publication checks branch and destination, refreshes the base and searches for existing work before pushing or opening a PR. Actions owns job execution, artifacts, checks and run history. Record the workflow, ref, run ID and expected downstream check. A token-triggered workflow may require approval or fail to trigger another workflow, so verify actual results. Use a scoped GitHub App installation for unattended publication where required. Keep the app signing key protected. Pin each participating repository revision in a multi-repo change and record release order and related reviews, with separate merge and recovery evidence for each repo. [Git worktree](https://git-scm.com/docs/git-worktree) · [GitHub API via CLI](https://cli.github.com/manual/gh_api) · [Workflow runs](https://docs.github.com/en/rest/actions/workflow-runs) · [Workflow token behavior](https://docs.github.com/en/actions/concepts/security/github_token) · [GitHub App installation tokens](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)

## Integration scope

Vercel and Supabase own the active application integration path. The catalog below captures areas Crake may cover as supported operations mature. Track each integration by the external system it calls and the specific capabilities its tests prove.

| Capability | Candidate integrations |
| --- | --- |
| Infrastructure | AWS, GCP, Kubernetes |
| Application hosting | Vercel, Railway, Fly.io |
| AI compute | Nebius, Daytona, Beam |
| Observability | OpenTelemetry, PostHog, Datadog |
| Notifications and incident management | Slack, PagerDuty, incident.io |
| Secret management | Vault, Infisical, OpenBao |
| Project management and knowledge | Jira, Linear, Confluence, Notion |
| Security and policy | SonarCloud, Okta, Kyverno, Trivy |
| Networking | Cloudflare, Cilium, Envoy, Istio |
| Databases | Supabase, PlanetScale, Neon, ClickHouse |
| CI/CD | GitHub, GitLab, Argo CD, Helm |
| Infrastructure as code | Terraform, Pulumi, OpenTofu, AWS CloudFormation |
| General events and APIs | Custom webhooks and scoped HTTP operations |

Before adding an integration, identify its first caller, the exact read or write it needs, the service owner, credential and target scope, and how to verify the outcome. Keep the adapter under `internal/integrations/<name>` and put cross-system coordination in the workflow that needs it. Add an app scaffold provider only when the integration changes app files or coordinates app setup or deployment. [Current priorities](../ROADMAP.md) · [Dependency register](dependencies.md)
