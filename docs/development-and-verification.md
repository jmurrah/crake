# Development and verification

Crake verifies structure, bindings and execution conditions, and runs developer-owned checks. Preserve ordinary app commands and show which evidence each check supplies.

## Test the current CLI

### Credential-free checks

Run from the Crake checkout with Go 1.26 or newer.

~~~sh
go test -count=1 ./...
go vet ./...
go build -o ./crake ./cmd/crake
./crake --help
~~~

The test suite exercises CLI input and exit codes, destination preservation, initialization prerequisites, Supabase recovery, and Vercel Preview recovery. The hosted workflow tests use stand-ins for upstream commands and provider responses. POSIX command stand-ins skip on Windows. The help output should list `init`, `init --check`, `connections`, and `preview`.

For one workflow, run its existing behavior test directly.

~~~sh
go test ./internal/scaffold/providers/supabase -run '^TestInitResumesAfterReadinessFailure$' -v
go test ./internal/scaffold/providers/vercel -run '^TestPreviewResumesAfterUnconfirmedSubmission$' -v
~~~

### Hosted smoke test

Choose a Supabase organization approved for a new disposable project and a disposable Vercel team project. Load the four [Supabase settings](../README.md#build-and-run) in your shell. Run the following from the Crake checkout. Pick a fresh name so the test gets its own directory and hosted project.

~~~sh
app="crake-smoke-$(date +%s)"
./crake init --check
./crake init "$app"
(cd ".test-apps/$app" && npm run dev)
~~~

The preflight should show the expected account and organization. Init should print the new app path and write `.crake-supabase-ref` and `.env.local` in that app. After Next.js starts, check it from another terminal.

~~~sh
curl -fsS -w '\nHTTP %{http_code}\n' http://localhost:3000/api/smoke
~~~

Expect HTTP 200 and `{"message":"crake-ready"}`. Stop the dev server after checking it. To check recovery, retain the recorded ref and run `./crake init "$app" --resume` from the checkout root. It should use the same project ref, with one fixture migration in project history. The stand-in test also exercises interruption during readiness and an unconfirmed migration response.

Set the [Vercel settings](../README.md#vercel-setup) and use a project with a ready Production baseline. Run these in the original shell from the checkout root.

~~~sh
./crake preview "$app"
./crake preview "$app" --resume
~~~

Both commands should print the same Preview URL. Crake checks the exact deployment's `/api/smoke` before printing it. If Preview protection requires it, load the existing bypass secret through the environment. Confirm the same ID in `.test-apps/$app/.vercel/crake-deployment-id`. Review the exact resources in the dashboards before removing the disposable projects or deployments. Record the observed provider IDs, result, and cleanup in the [roadmap](../ROADMAP.md#verification-remaining) or the change's verification notes.

## How the current path works

1. The CLI parses flags, prompts when interactive, and calls the app workflow. `init --check` reads account and settings without creating an app or project.
2. The Next.js framework package runs the official initializer. Supabase setup creates the project, records its ref, verifies readiness, applies the fixture migration, and writes the route and public app settings. The route uses the publishable key to read the fixture.
3. The Vercel workflow supplies the same public app settings to a Preview build. It saves the attempt before upload and uses provider metadata to identify the deployment. Resume reuses the recorded attempt, and a successful result requires a response from the deployed smoke route.

## Onboarding and isolated execution

### Guided init verification

The [guided init reference](init-onboarding.md) records the implemented order and credential-free verification. For a live trial, choose a fresh app name and disposable Supabase organization and Vercel team. Verify that both provider menus default to None and that discovery begins only after the local choices. Sign in, confirm the cloud targets, and check that the recorded Supabase project, Vercel project, and ready Production deployment match the review. With both services enabled, check the deployed `/api/smoke` response.

Run a create-only setup and check that the provider IDs appear under `resources` in `platform.yaml`. Verify that Supabase has no Crake fixture or app environment settings, and that Vercel has no uploaded deployment. Run a configured Vercel setup with **Skip for now** and verify it still saves the app connection. Confirm that **Deploy to Production** is the default when configuring Vercel. Exercise both deployment choices on a disposable target.

Exercise retry after a failed build and confirm the same provider project IDs before and after resuming. On a separate disposable failed attempt, compare the cleanup confirmation list against both provider dashboards, approve cleanup, and verify each resource's removal. Record tool versions and macOS and Windows terminal results. For an existing checkout see [project discovery](project-model.md#existing-project-discovery). [Guided init and recovery](../README.md#guided-init)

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
| Live preview | Resolve the approved deployment, source, database binding, and safe smoke operation | Evidence tied to the actual Preview project and route. |
| Release | Independently read active routing, deployment, schema and a scoped post-deploy probe | The approved change reached the intended target and works there. |

A check request includes profile, revision, prerequisites, timeout, isolation, allowed targets, and fixture class. Its result includes duration, status, evidence pointer, exact environment and cleanup. Redact at collection. Preserve the first failure when a retry passes. Surface edits to required commands, assertions, workflows, or policies for independent review. [Supabase database testing](https://supabase.com/docs/guides/database/testing) · [RLS testing context](https://supabase.com/docs/guides/database/postgres/row-level-security)

## Example contract for a task application

The Next.js server starts sending optional `due_at` for a task. A feature branch has the migration, and the observed database may still use the older schema.

1. Link the repository, handler, wrapper, Supabase binding, table, and migration. Compare source revision, deployment and live schema separately. Report a missing column when evidenced, and an explicit gap when metadata is unavailable.
2. Use a disposable Supabase instance to run the same write against the prior schema. Reproduce the error. Apply the reviewed additive migration and rerun the operation. Check omitted or null due dates, timezone handling, and that an unrelated user cannot access the owner’s row.
3. Prepare a report with the app and migration changes, impacted consumers, original failure, passing checks, and coverage limits. An existing Vercel preview uses an isolated approved database. Verify the preview maps to the selected revision and check if its target still has the old schema.
4. Repeat from a clean second checkout with independently authorized credentials. Verify that rebuilding the evidence cache produces equivalent findings and inspect provider audit records for unintended writes. When this change goes through a release, the existing database owner applies the compatible schema before the web writer and each outcome is verified.

The current hosted smoke fixture establishes a simple anonymous read. The task example exercises the richer write, schema compatibility, and role contract. Keep these evidentiary claims distinct.

## Acceptance trials

Use synthetic projects, disposable resources, and separate test accounts. Record exact tool versions, scope, requests, duration, cost and cleanup. Default Go tests run without hosted credentials. Live integration claims require live evidence. The design records 31 offline checks from its earlier synthetic contract kit. Those results describe that kit’s fixtures and carry no live integration evidence.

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
| Hosted-first flow | Run the real Next.js starter against its new Supabase project, interrupt and resume from the recorded ref, and verify the exact Vercel preview when that integration is enabled. Inspect generated files and progress for secret exposure. |
