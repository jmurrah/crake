# Provider integrations

Provider adapters translate a narrow request into a supported CLI, SDK, or REST operation. Return the provider identity, scope, capability, and evidence. Gate writes by operation and owner. Underlying account access and authorization for the selected project are separate checks.

## Credentials and trust

Developer and application credentials are used now; CI release roles, workers and model adapters below describe future workflows. Provider pages define the actual supported sign-in paths.

| Caller | Credential and boundary |
| --- | --- |
| Developer | Git credentials for source operations and official `gh`, `vercel`, or `supabase` sessions for supported operations. Use explicit approved credentials when a separate API client needs them. |
| CI | Minimal workflow-token permissions or short-lived OIDC credentials. Release roles belong to protected release jobs. |
| Application | Host-managed secrets or workload identity scoped to its environment and runtime operation. Public web config can include the Supabase URL and publishable key. |
| Reader, tester, or repair worker | Limited provider reads, an isolated test identity, and short-lived job credentials. A separate publisher can use a GitHub App installation token for the approved repositories. |
| Model adapter | User-selected provider credential or approved local endpoint. Pass redacted excerpts and scoped tool results. Direct shell, raw credentials, cloud SDK and release authority stay outside the model. |

Report the account and target before private reads. Handle expiry and record which credential source authenticated. Use supported session interfaces and account for any plaintext fallback. Exclude secrets from arguments, child environments without a need, generated files, Git, cached output and model input. Separate secret setup from ordinary discovery. Review the destination, purpose, and permissions, use environment-specific secret settings, and verify new credentials and consumers before revoking old values. [GitHub CLI login](https://cli.github.com/manual/gh_auth_login) · [GitHub OIDC](https://docs.github.com/en/actions/concepts/security/openid-connect) · [GitHub Actions secrets](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets)

## Next.js

Use official `create-next-app` as described in [guided init](init-onboarding.md). TypeScript and npm are defaults, not requirements; both languages and all listed package managers are supported. [Next.js installation](https://nextjs.org/docs/app/getting-started/installation) · [create-next-app](https://nextjs.org/docs/app/api-reference/cli/create-next-app)

## Supabase

[Supabase support and remaining work](providers/supabase.md) covers database provisioning, application settings, credentials and recovery.

## Vercel

[Vercel support and remaining work](providers/vercel.md) covers hosting, Production deployment, credentials and recovery.

## Git and GitHub

Git and GitHub Actions serve the Crake repository today. The following describes planned integration with developers’ repositories, not implemented CLI commands.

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
