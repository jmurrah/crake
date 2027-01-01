# Vercel

Crake creates a Vercel project for a new Next.js app. Choose **Vercel** under Hosting in [guided init](../init-onboarding.md). Production deployment is selected by default. Choose **Deploy manually later** to connect hosting without uploading the app.

## Supported today

Shared setup and recovery rules are in [guided init](../init-onboarding.md).

| Operation | What Crake does |
| --- | --- |
| Developer sign-in | Uses the managed Vercel CLI for authentication and management requests. Checks `VERCEL_TOKEN` or the existing CLI session. Offers browser login, masked token entry and a sign-in recheck when needed. The CLI can reuse browser sign-in. Crake does not save manually entered tokens. |
| Target selection | Lists accessible teams, validates the shared app name against Vercel naming rules and checks for a conflicting project in the selected team. |
| Provisioning | Creates a Next.js project after review and verifies the returned name, project ID and team ID. When [Supabase](supabase.md) is selected, sets its public URL and publishable key for Production at project creation. |
| Deployment | Uploads the local app directly to the selected project through the managed CLI. No GitHub remote is required. Manual setup verifies project access and leaves deployment to the developer. |
| Verification | Matches the recorded attempt to the selected project and Production target, waits for a ready deployment and reports a verified Vercel alias. Application HTTP behavior is outside this check. |
| Connection status | Records team and project IDs as the `hosting` connection in `platform.yaml`. Live checks verify scoped project read access using the CLI session or `VERCEL_TOKEN`. Offline checks inspect the declaration only. |
| Recovery | Reuses confirmed project IDs. Checks team inventory after an uncertain create. Saves an attempt ID before upload and searches deployment metadata on retry. A failed or canceled build can be retried. An absent attempt requires dashboard confirmation and another inventory check before resubmission. |
| Failed deployment | Offers retry, completion with hosting connected, or cloud cleanup. Finishing without another upload cannot cancel a submission Vercel already accepted. |
| Cleanup | Displays the project and team IDs. After confirmation, verifies the target and deletes the recorded cloud project and its deployments. Local app files remain. |

## Still to add

- **Existing projects.** Discover projects by team, inspect the project root and repository linkage, and review changes before adoption. Keep adopted projects outside automatic cleanup.
- **Deployment inspection.** Resolve the source revision and environment of an existing deployment, identify which deployment serves traffic and report missing source metadata.

## Verification remaining

Run a disposable hosted trial covering browser sign-in, session reuse, manual setup, Production URL verification, interrupted upload recovery and confirmed cleanup. Local CLI stand-ins cover orchestration only. Confirm cleanup removes only the recorded project and never local files.

[Connection status](../../README.md#connection-status) · [Provider adapter](../../internal/integrations/vercel) · [Setup workflow](../../internal/workflows/initproject) · [Upstream references](../../internal/toolchain/reference/README.md#vercel)
