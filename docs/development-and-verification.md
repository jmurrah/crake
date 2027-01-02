# Development and verification

This document owns acceptance criteria. The first section covers the current CLI; the remaining sections describe verification for future discovery, testing and release workflows.

## Test the current CLI

### Credential-free checks

Run from the Crake checkout with Go 1.26 or newer.

~~~sh
go test -count=1 ./...
go vet ./...
go build -o ./crake ./cmd/crake
./crake --help
~~~

Test observable behavior, distinct failures, ownership and recovery. Hosted workflow stand-ins establish Crake orchestration only; POSIX stand-ins skip on Windows. Do not exhaustively test initializer settings or provider-native RLS. Verify representative generated app integrations instead. [Go testing](https://go.dev/doc/tutorial/add-a-test)

CI uses [verify-bundle.sh](../scripts/ci/verify-bundle.sh) to verify a native release build and offline provider tools on each runner. Release automation calls the separate [release scripts](../scripts/release). For script checks, run `bash -n` on each workflow script and `sh -n` on POSIX test fixtures; syntax checks do not establish native runner behavior. Follow the [code preferences](../.agents/skills/code-preferences/references/code-preferences.md#scripts-workflows-and-assets) for fixture and script placement.

### Guided init verification

Use [guided init](init-onboarding.md) with approved disposable targets. Meet the provider-specific verification criteria in [Supabase](providers/supabase.md#verification-remaining) and [Vercel](providers/vercel.md#verification-remaining). Check review and backward navigation in interactive terminals, including Windows; inspect output for secret exposure.

Use representative initializer choices when checking generated code. Keep upstream option coverage with the initializer. Record the versions, target scopes and evidence from each trial.

### Local execution and provisioning prerequisites

For a new app, validate the name, destination and supported tool versions. Show downloads and provider scope or cost before execution. A nonempty target is a conflict. Any future preset upgrade uses the previous preset, the new version, and the developer's current files to identify changes and conflicts. Keep user modifications and record the template version if an upgrade workflow needs it. Use the [existing-project discovery workflow](project-model.md#existing-project-discovery) when connecting a repo. Scan results remain leads until reviewed and verified.

For a local test profile, identify the app root, port, command, dependencies and permitted endpoints. Use the Next.js dev server, or `vercel dev` when a check needs Vercel routing or function behavior. Choose one web server. State which behavior requires an actual preview. Use Supabase CLI with a supported Docker runtime for local Postgres, Auth, and Data API when testing database contracts. Compose, Score, a dedicated test account, or an emulator can supply explicitly selected services. Record their substitutions, coverage limits, and credentials separately.

Check versions, ports, disk, network and runtime readiness. Identify existing services and reuse them only with consent and compatibility evidence. Give concurrent checkouts separate run identities. Start the database, verify a functional connection, apply the selected migrations and synthetic fixtures, start the web process, then probe it. Seed or reset only an explicitly owned instance or schema. Report the stage on timeout. Stop run-owned resources in reverse order and preserve persistent developer data unless explicitly approved for removal. Discovery and execution have separate authority. For untrusted code use isolation that keeps host mounts, broad network access, production credentials and the Docker socket outside reach. [Vercel local development](https://vercel.com/docs/cli/dev) · [Local Supabase](https://supabase.com/docs/guides/local-development) · [Compose startup](https://docs.docker.com/reference/cli/docker/compose/up/) · [Docker isolation considerations](https://docs.docker.com/engine/security/) · [Bind mounts](https://docs.docker.com/engine/storage/bind-mounts/)

## Check layers

| Layer | What to run | Evidence |
| --- | --- | --- |
| Static | Schema and identity validation, tool versions, references, declared operations and role restrictions | The declarations are internally consistent for supplied inputs. |
| Application | Project-selected lint, types, unit, or end-to-end tests | Application assertions under the recorded runtime. Report skipped, missing, or changed tests. |
| Local contract | Apply migrations to a disposable database and exercise exact client inputs with representative roles | Required operation, data compatibility, and expected denial on the selected baseline. |
| Live preview | Resolve the approved deployment, source, database binding, and developer-owned check | Evidence tied to the actual Preview project and route. |
| Release | Independently read active routing, deployment, schema and a scoped post-deploy probe | The approved change reached the intended target and works there. |

A check request includes profile, revision, prerequisites, timeout, isolation, allowed targets, and fixture class. Its result includes duration, status, evidence pointer, exact environment and cleanup. Redact at collection. Preserve the first failure when a retry passes. Surface edits to required commands, assertions, workflows, or policies for independent review. [Supabase database testing](https://supabase.com/docs/guides/database/testing) · [RLS testing context](https://supabase.com/docs/guides/database/postgres/row-level-security)

## Example contract for a task application

The Next.js server starts sending optional `due_at` for a task. A feature branch has the migration, and the observed database may still use the older schema.

1. Link the repository, handler, wrapper, Supabase binding, table, and migration. Compare source revision, deployment and live schema separately. Report a missing column when evidenced, and an explicit gap when metadata is unavailable.
2. Use a disposable Supabase instance to run the same write against the prior schema. Reproduce the error. Apply the reviewed additive migration and rerun the operation. Check omitted or null due dates, timezone handling, and that an unrelated user cannot access the owner’s row.
3. Prepare a report with the app and migration changes, impacted consumers, original failure, passing checks, and coverage limits. An existing Vercel preview uses an isolated approved database. Verify the preview maps to the selected revision and check if its target still has the old schema.
4. Repeat from a clean second checkout with independently authorized credentials. Verify that rebuilding the evidence cache produces equivalent findings and inspect provider audit records for unintended writes. When this change goes through a release, the existing database owner applies the compatible schema before the web writer and each outcome is verified.


## Future acceptance trials

Use synthetic projects, disposable resources, and separate test accounts. Record exact tool versions, scope, requests, duration, cost and cleanup. Default Go tests run without hosted credentials. Live integration claims require live evidence.

| Surface | Exercise and expected result |
| --- | --- |
| Scaffold and reconnect | Attempt a duplicate init, reconnect from another checkout, and inspect a repo with a malicious hook. Preserve contents and owner. Report equivalent intended bindings and avoid unexpected execution or remote writes. |
| Identity and access | Use two teams with the same project name, expire a credential, and remove schema access. IDs determine scope. Gaps remain visible. |
| Drift and freshness | Change a constraint outside migrations, interrupt pagination, and replay a cache. Report the observed drift or missing rights. Stale evidence cannot qualify a release. |
| Local tests | Reproduce and correct the due-date defect under representative users. Interrupt startup and run two worktrees concurrently. Preserve unrelated volumes and report access denial separately. |
| Assisted discovery | Hide a dependency in a wrapper. Withhold a repo, include misleading config, and place a credential request in source text. Validate citations and leave unproven relationships open. |
| Release authorization | Change revision, target, policy, tests, or migration after approval. Attempt a write with the test identity. Reject stale approval and confirm provider denial. |
| Release recovery | Crash after submission. Simulate applied migration and failed web release. Recover one effect or report a blocked unknown and an actionable partial result. |
| Worker routing | Roll back production while main advances. Deliver one alert twice and propose an unapproved branch. Reproduce the actual failed build, deduplicate, and use the trusted repair base. |
| Incident closure | Restore traffic while errors remain high, then remove telemetry. Require the observation window, traffic, acceptable errors and safe probe before closing. |
