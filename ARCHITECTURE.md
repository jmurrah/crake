# Crake architecture

Crake is a Git-first Go CLI that coordinates application setup, service connections, and verification. Local commands, CI checks, and independent workers can use the same operation contracts under different identities. Git owns source and reviewed intent. Providers own live resources. The designated release system owns production writes.

## Go and hosted-first delivery

Guided init creates a Next.js App Router application with optional new Supabase and Vercel projects. When both providers are configured and the user chooses to deploy, guided init checks the database fixture in the first Production deployment. The separate Preview workflow uses a project with a ready Production baseline. Supabase supplies Postgres and the Data API, and the official Vercel CLI can deploy the local source before the app has a GitHub remote. This path keeps the first delivery focused on provider identity, readiness, application access, and recovery. The developer can also run the generated app locally with npm against the same disposable hosted project.

Crake ships a Go binary for orchestration, with ordinary Go packages, standard library I/O, and macOS and Windows CLI checks. The task application's due-date exercise defines an important contract for repository discovery and repeatable local checks. See the [dependency register](docs/dependencies.md) for tool and library boundaries.

## Operating model

The project goal is an open-source CLI that developers can run in their own checkout and extend with infrastructure they control. Hosted-first refers to the generated application's Supabase project and Vercel preview. The CLI runs locally and talks to those providers directly. Git stores reviewed intent, providers retain live resource state, and the developer or their existing release system owns credentials and changes.

For automation, start with an interactive run or a manually dispatched CI job. A team can run a dedicated worker on a host it controls when private networking, long jobs, local inference, or residency requires it. The operator owns credentials, uptime, costs, and recovery. Select a host after testing access to the required services, isolation, and restart behavior. See [worker choices](docs/automation.md#model-and-worker-choices).

## CLI and workflow boundaries

| Package | Owns |
| --- | --- |
| [`cmd/crake`](cmd/crake) | Process startup, signals, and exit. |
| [`internal/workflows/initproject`](internal/workflows/initproject) | Creates and resumes a guided project from an authorized plan and owns its operation receipt and cleanup. |
| [`internal/workflows/preview`](internal/workflows/preview) | Selects a hosting connection and invokes its preview adapter. |
| [`internal/cli`](internal/cli) | Dispatch, help, and exit status. Command packages own arguments, prompts, and output for `init`, `preview`, and `connections`. |
| [`internal/connections`](internal/connections) | Reads project connection declarations or local receipts and coordinates read-only status checks. |
| [`internal/scaffold`](internal/scaffold) | Shared app destinations and file operations. `frameworks/nextjs` runs the upstream initializer and resolves App Router paths. |
| [`internal/scaffold/providers`](internal/scaffold/providers) | App-specific service workflows, generated integration files, and recovery receipts. Supabase owns the database binding. Vercel uses that binding when deploying the Preview. |
| [`internal/toolchain`](internal/toolchain) | Owns release pins, embedded provider CLI archives, verified extraction, and local reference bundles. |
| [`internal/integrations`](internal/integrations) | One package per external system. Integrations handle service identity, supported APIs or CLIs, request and response handling, and provider errors. |

The CLI calls workflows and integration operations. App workflows compose framework and integration packages. Common scaffold operations support both framework and app workflow packages. Integrations stay independent of the CLI and scaffold so a future discovery or observability workflow can reuse them. Add AWS and GCP as integration siblings when the first supported operation needs each. Split a provider by service when its scope grows. Use capability names for discovery and documentation, since a single provider can span infrastructure, databases, secrets, and telemetry. [Go module layout](https://go.dev/doc/modules/layout) · [Integration scope](docs/integrations.md#integration-scope)

- Prefer ordinary Go functions and standard library packages. Extend the operation contracts when a real caller needs them. Keep provider behavior, prompts, application source, and execution policy at their respective boundaries.
- Pass cancellation through HTTP and subprocesses. Keep results on stdout when a command has a result channel. Send progress and diagnostics to stderr. Report invalid input, denied access, missing evidence, execution failure, and uncertain remote outcomes distinctly.
- Use the official upstream framework initializer. It owns the starter, dependencies, lockfile, and ignore rules. The generated app runs with its normal framework tools and public provider configuration.

## Read by change

| Change | Read | What to establish |
| --- | --- | --- |
| CLI operations, project configuration, discovery, or drift | [Project model and evidence](docs/project-model.md) | Caller, scope, target identity, source revision, evidence and coverage |
| Terminal appearance, prompts, and human-facing output | [Terminal style guide](docs/terminal-style.md) | Visual consistency, feedback, accessible rendering, output streams, and verification |
| Guided init and first provider connections | [Guided init](docs/init-onboarding.md) | Prompt order, account and target evidence, supported session interfaces, local bindings, and acceptance |
| Next.js setup, Supabase, Vercel, GitHub, or authentication | [Provider integrations](docs/integrations.md) | Supported interface, credential source, operation authority, output and recovery |
| Developer commands, fixtures, readiness, or acceptance tests | [Development and verification](docs/development-and-verification.md) | Environment, fixture, execution authority, positive and denial cases, cleanup |
| Release routing, approvals, deployment, or migration rollout | [Release and recovery](docs/release-and-recovery.md) | Failed and intended revisions, trusted owner, approval inputs, receipt and independent verification |
| Resource ownership, OpenTofu, Score, Docker Compose, or AWS | [Infrastructure and workloads](docs/infrastructure.md) | Resource owner, target and backend, generated artifacts, permissions and compatibility |
| Models, repair, workers, alerts, or job persistence | [Automation and observability](docs/automation.md) | Model and worker scope, evidence, budgets, durable state, authorization and closure |
| Add, change, or remove a tool or library | [Dependency register](docs/dependencies.md) | Adoption trigger, status, rationale, ownership, compatibility and test evidence |

## Milestones and evidence

| Outcome | Evidence |
| --- | --- |
| Local scaffold | Fresh start runs the official Next.js initializer. A collision preserves the existing destination. Go builds and tests run on supported macOS and Windows targets. |
| Hosted Supabase connection | The new app returns the expected fixture at `/api/smoke` using its newly provisioned project. A readiness failure resumes with the recorded ref. Diagnostics and app files exclude elevated credentials. |
| Verified hosted preview | The selected Vercel team and project return a ready Preview URL that passes the same smoke check. Recovery after interruption reuses both provider IDs. |
| Reviewable discovery and compatibility | An authorized existing checkout produces a repeatable map with provenance, visible access gaps, and a reproducible contract test. A second checkout can verify the proposed repair. |
| Governed delivery and investigation | The appropriate owner reviews and executes a scoped change. Recovery tests demonstrate one effect or a blocked unknown. An investigation closes on independent recovery evidence. |

See the [roadmap](ROADMAP.md) for the current checkout status and the proposed sequence for reaching these outcomes.

## Applying the design to a change

Before implementation, use the table above to read the applicable notes and dependency entries. Trace the normal path and the failure or recovery path. Name the tool, actor, target, data or state touched, and evidence required. When a PR is opened, put that rationale and the verification results in its description. Link the specific sections and explain how the change applies them. Update the notes in the same change when a decision changes. See the [contributor guidance](AGENTS.md) and [PR description template](.github/pull_request_template.md).
