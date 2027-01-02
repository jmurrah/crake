# Supabase

Crake creates a hosted Supabase project for a new Next.js app. Choose **Supabase** under Database in [guided init](../init-onboarding.md). Hosting is optional.

## Supported today

Shared setup and recovery rules are in [guided init](../init-onboarding.md).

| Operation | What Crake does |
| --- | --- |
| Developer sign-in | Checks `SUPABASE_ACCESS_TOKEN` when set. Otherwise offers browser sign-in through the managed CLI or a masked personal access token prompt. Verifies the account through the Management API. Browser tokens pass through a private temporary directory and are removed from disk before setup continues. |
| Target selection | Lists accessible organizations and available regions. Checks project names within the selected organization and prompts for a different name on conflict. |
| Provisioning | Creates a project after review and records its ref. Uses `SUPABASE_DB_PASSWORD` if supplied. Otherwise generates a password for the create request and discards it. Reset it in Supabase if needed. |
| Readiness | Confirms the project ref and organization, waits for healthy database and REST services, and retrieves a publishable key. This check does not exercise application queries or row policies. |
| Application setup | Installs `@supabase/supabase-js` using the selected package manager. Adds a `createClient()` helper in `lib/supabase/browser.ts` or `.js`, under `src/` when selected. Writes `NEXT_PUBLIC_SUPABASE_URL` and `NEXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY` to `.env.local`. Leaves application schema and UI to the developer. |
| Hosting | When creating a [Vercel](vercel.md) project, passes those two public settings to Production even if deployment is deferred. |
| Connection status | Records the organization slug and project ref as the `database` connection in `platform.yaml`. Live checks require `SUPABASE_ACCESS_TOKEN`, verify the declared target and report its status. Offline checks inspect the declaration only. |
| Recovery | Detects unfinished setup by app name. Reuses the recorded ref with authorized credentials. Checks organization inventory after an uncertain create. A name match alone cannot establish ownership. |
| Cleanup | Displays the project ref and organization. After confirmation, verifies the target and deletes the recorded cloud project and its data. Local app files and settings remain. |

## Still to add

- **Existing projects.** Discover projects in the selected organization, inspect bindings read-only and preview changes before connecting. Keep adopted projects outside automatic cleanup.
- **Reusable sign-in.** Investigate a supported way to reuse browser authorization for later Management API calls without copying credentials into the app.
- **Optional application services.** Add Auth, private Storage with per-user file access, and Realtime subscriptions to developer-selected tables. Review each feature’s access requirements before enabling it.

## Verification remaining

Run browser sign-in and provisioning against a disposable organization. Verify service readiness, public settings, SDK initialization, recovery with an authorized second account and confirmed cleanup. Local provider doubles cover orchestration only. Verify cleanup preserves local app files.

[Connection status](../../README.md#connection-status) · [Provider adapter](../../internal/integrations/supabase) · [App integration](../../internal/scaffold/providers/supabase) · [Upstream references](../../internal/toolchain/reference/README.md#supabase)
