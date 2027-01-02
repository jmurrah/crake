# Crake architecture

Crake is a Git-first Go CLI that coordinates application setup, service connections, and verification. Local commands, CI checks, and independent workers can use the same operation contracts under different identities. Git owns source and reviewed intent. Providers own live resources. The designated release system owns production writes.

## Go and hosted-first delivery

The current CLI runs locally and supports the [guided init workflow](docs/init-onboarding.md), [connection status](docs/project-model.md#connections), and bundled provider tools and references. All other platform operations are future work unless explicitly marked implemented. See [dependencies](docs/dependencies.md) for the selected libraries and reuse decisions.

## Operating model

The project goal is an open-source CLI that developers can run in their own checkout and extend with infrastructure they control. Hosted-first refers to the generated application's Supabase project and Vercel Production deployment. The CLI runs locally and talks to those providers directly. Git stores reviewed intent, providers retain live resource state, and the developer or their existing release system owns credentials and changes.

For automation, start with an interactive run or a manually dispatched CI job. A team can run a dedicated worker on a host it controls when private networking, long jobs, local inference, or residency requires it. The operator owns credentials, uptime, costs, and recovery. Select a host after testing access to the required services, isolation, and restart behavior. See [worker choices](docs/automation.md#model-and-worker-choices).

## CLI and workflow boundaries

| Package | Owns |
| --- | --- |
| [`cmd/crake`](cmd/crake) | Process startup, signals, and exit. |
| [`internal/workflows/initproject`](internal/workflows/initproject) | Creates and resumes a guided project from an authorized plan and owns its operation receipt and cleanup. |
| [`internal/cli`](internal/cli) | Dispatch, help, and exit status. Command packages own arguments, prompts and presentation; use separate files in each package for configuration, forms, review and recovery as responsibilities grow. |
| [`internal/connections`](internal/connections) | Reads authoritative project connection declarations and coordinates read-only status checks. |
| [`internal/scaffold`](internal/scaffold) | Shared app destinations and file operations. The Next.js package runs the official initializer. |
| [`internal/scaffold/providers`](internal/scaffold/providers) | App-specific service setup and generated integration files. Supabase owns its generated client and public settings; the initialization workflow composes them with hosting. |
| [`internal/toolchain`](internal/toolchain) | Owns release pins, embedded provider CLI archives, verified extraction, and local reference bundles. |
| [`internal/integrations`](internal/integrations) | One package per external system. Integrations handle service identity, supported APIs or CLIs, request and response handling, and provider errors. |

The CLI calls workflows and integration operations. App workflows compose framework and integration packages. Common scaffold operations support both framework and app workflow packages. Integrations stay independent of the CLI and scaffold so a future discovery or observability workflow can reuse them. Add AWS and GCP as integration siblings when the first supported operation needs each. Split a provider by service when its scope grows. Use capability names for discovery and documentation, since a single provider can span infrastructure, databases, secrets, and telemetry. [Go module layout](https://go.dev/doc/modules/layout) · [Integration scope](docs/integrations.md#integration-scope)

- Prefer ordinary Go functions and standard library packages. Extend the operation contracts when a real caller needs them. Keep provider behavior, prompts, application source, and execution policy at their respective boundaries.
- Pass cancellation through HTTP and subprocesses. Keep results on stdout when a command has a result channel. Send progress and diagnostics to stderr. Report invalid input, denied access, missing evidence, execution failure, and uncertain remote outcomes distinctly.
- Use the official upstream framework initializer. It owns the starter, dependencies, lockfile, and ignore rules. The generated app runs with its normal framework tools and public provider configuration.

For file-level ownership within a package, use the [code organization standards](docs/code-standards.md). CI and release workflows define job orchestration; `scripts/ci/` and `scripts/release/` own execution logic. For a practical trace through the current code, see the [code walkthrough](docs/code-walkthrough.md).

## Read by change

| Change | Read | What to establish |
| --- | --- | --- |
| CLI operations, project configuration, discovery, or drift | [Project model and evidence](docs/project-model.md) | Caller, scope, target identity, source revision, evidence and coverage |
| Terminal appearance, prompts, and human-facing output | [Terminal style guide](docs/terminal-style.md) | Visual consistency, feedback, accessible rendering, output streams, and verification |
| Guided init and first provider connections | [Guided init](docs/init-onboarding.md) | Prompt order, account and target evidence, supported session interfaces, local bindings, and acceptance |
| Next.js setup, Supabase, Vercel, GitHub, or authentication | [Provider integrations](docs/integrations.md) | Supported interface, credential source, operation authority, output and recovery |
| File organization, definitions, workflow YAML, and scripts | [Code standards](docs/code-standards.md) | Owning package, shared values/rules, script or fixture placement |
| Developer commands, fixtures, readiness, or acceptance tests | [Development and verification](docs/development-and-verification.md) | Environment, fixture, execution authority, positive and denial cases, cleanup |
| Release routing, approvals, deployment, or migration rollout | [Release and recovery](docs/release-and-recovery.md) | Failed and intended revisions, trusted owner, approval inputs, receipt and independent verification |
| Resource ownership, OpenTofu, Score, Docker Compose, or AWS | [Infrastructure and workloads](docs/infrastructure.md) | Resource owner, target and backend, generated artifacts, permissions and compatibility |
| Models, repair, workers, alerts, or job persistence | [Automation and observability](docs/automation.md) | Model and worker scope, evidence, budgets, durable state, authorization and closure |
| Generated agent files or optional skills | [Agent files proposal](docs/agent-files.md) | Baseline instructions, catalog ownership, licensing, and collision behavior |
| Add, change, or remove a tool or library | [Dependency register](docs/dependencies.md) | Adoption trigger, status, rationale, ownership, compatibility and test evidence |

## Milestones and evidence

The [roadmap](ROADMAP.md) owns delivery priorities and [verification](docs/development-and-verification.md) owns acceptance criteria. The longer-term milestones are repeatable, scoped discovery and compatibility analysis, followed by governed delivery and incident investigation.

## Applying the design to a change

Follow [contributor guidance](AGENTS.md) for implementation, research and review. Use the [PR description template](.github/pull_request_template.md) to link the applicable decisions and verification evidence.
