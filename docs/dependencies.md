# Dependency register

Record what a tool owns, why it is used, and the conditions for future adoption. Exact versions live in `go.mod`, the managed tool manifest and app lockfiles; do not duplicate version inventories here. Keep only current choices and concrete future candidates. Before adding custom reusable code, review this register and test the existing alternatives against the actual requirement.

## Core and starter stack

| Tool or package | Status and adoption condition | Rationale and ownership | Verification |
| --- | --- | --- | --- |
| Go, standard library, `go.mod` | In use for the CLI. Go 1.26 is the module floor. CI reads the preferred toolchain from `go.mod`. | Binary distribution, command parsing, files, structured subprocess arguments, HTTP/JSON, contexts, and Go tests. The Go module owns the runtime floor. | `go test ./...`, `go vet ./...`, builds on supported macOS and Windows. Exercise native subprocess shims on the target OS. |
| Node.js, npm, npx | In use for scaffold and generated application. The supported initializer determines the Node floor. | Next.js initializer installs application dependencies. App lockfile and supported Node LTS determine the tested setup. | Record Node/npm versions in generated-app trials. Verify a clean lockfile install using `npm ci` where the app's checks require it. |
| [go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3) | In use for the connection manifest. | The YAML project maintains the parser. Crake applies bounded input, strict fields, and rejects aliases and custom tags. | Verify valid declarations, duplicate keys, unsupported fields, aliases, and offline behavior. |
| `create-next-app`, `next`, `react`, `react-dom`, `typescript`, `@types/node`, `@types/react`, `@types/react-dom` | In use through the official initializer and generated app. | App Router starter; TypeScript and npm are defaults. Upstream chooses package versions, lockfile and ignore rules. | Clean scaffold and app startup, existing-destination preservation, and app-owned type/build checks. |
| Supabase CLI | In use for guided browser sign-in. | Managed release pinned in Crake. Browser login writes a token into a private temporary home; Crake reads it for Management API requests. | See [Supabase verification](providers/supabase.md#verification-remaining). |
| Supabase Management API | In use for scoped project provisioning. | Crake verifies identity, service health and publishable key metadata. | See [Supabase](providers/supabase.md). |
| `@supabase/supabase-js` | Installed for Supabase apps. | The generated browser helper creates a client using public settings. | Compile a representative app and check the helper imports. |
| Vercel CLI and authenticated CLI API | In use for scoped hosting and Production deployment. | The pinned CLI manages sign-in, project requests and uploads. | See [Vercel](providers/vercel.md). |

The [managed tool manifest](../internal/toolchain/tools.json) owns native CLI pins and integrity values. See [release packaging](release-and-recovery.md#releasing-crake-with-managed-tools) for the bundle and update contract. See [contributor rules](../AGENTS.md#standing-project-rules) for installation guidance.

## Terminal UI and Go compatibility

| Library | Current responsibility |
| --- | --- |
| [Huh](https://github.com/charmbracelet/huh) | Rich interactive forms, selectors, validation, masked fields and confirmation |
| [Bubble Tea](https://github.com/charmbracelet/bubbletea) | Interactive rendering and keyboard events through Huh |
| [Bubbles](https://github.com/charmbracelet/bubbles) | Existing MiniDot animation frames for stage progress |
| [Lip Gloss](https://github.com/charmbracelet/lipgloss) and [Charm term](https://github.com/charmbracelet/x/tree/main/term) | Styling, line widths, terminal detection and masked input |

Keep these libraries. Huh accessible mode is a basic prompting mode; it does not supply Crake's numbered selections and explicit back navigation. Huh spinner and Bubbles progress/spinner components do not supply the complete stage list with persistent results, nested installer version labels, and Crake's cancellation and output rules. A single Bubble Tea model could own more rendering if it becomes necessary, but migrating the current screens is not justified just to reduce line counts. Keep the small plain prompt and stage rendering adapters rather than introducing another TUI library. See the [terminal contract](terminal-style.md).

Use the resolved dependency graph and its Go requirements for compatibility; verify new modules against the selected Go toolchain before adoption.

## Reuse audit

| Current code | Reuse decision |
| --- | --- |
| [Argument parsing and help](../internal/cli/cli.go) | Evaluate Cobra before adding substantial commands or more shared flags. It supplies subcommands, flag parsing, help, and completion. Preserve guided init, connection status syntax and exit codes when testing a migration. [Cobra](https://cobra.dev/) |
| [Generated app settings reader](../internal/scaffold/providers/supabase/connection.go) | The reader accepts the subset Crake generates and explicitly rejects duplicate app settings. If Crake starts accepting arbitrary dotenv files, evaluate a maintained parser and verify its duplicate-key semantics before relying on it. [godotenv parser](https://github.com/joho/godotenv/blob/main/godotenv.go) |
| [Supabase](../internal/integrations/supabase) and [Vercel](../internal/integrations/vercel) clients | The pinned CLIs own sign-in. Supabase uses its scoped Management API with a PAT; Vercel management uses the authenticated CLI API. Existing Go SDKs do not cover the full management and recovery contract. [Supabase Go SDK](https://supabase.com/features/client-library-go) · [Vercel CLI API](https://vercel.com/docs/cli/api) |
| [Starter file publication](../internal/scaffold/files.go) and [init receipts](../internal/workflows/initproject/state.go) | Scaffold files use create-if-absent and matching-file retry; the init workflow owns its recovery receipt. An atomic replacement helper such as renameio permits replacing a file and does not export functions on Windows. Evaluate alternatives against both requirements. [renameio](https://github.com/google/renameio#readme) |

## Future tools by capability

These are adoption candidates, not current Crake dependencies. Do not implement an adapter or add a dependency until its first concrete operation needs it.

| Tool or package | Status and adoption condition | Ownership and rationale | Verification |
| --- | --- | --- | --- |
| `@anthropic-ai/sdk`, `openai`, `@google/genai`, Ollama local API | Proposed as selectable model adapters. Evaluate Claude as a pilot alongside other supported endpoints. | Provider SDK supplies model calls. Crake retains authorization, context limits, evidence validation and spend control. | Same fixture across candidates. Compare accuracy, cost, exposure, stop behavior and unsupported claims. |
| `pg`, `@types/pg`, Supabase CLI type generation, pgTAP | Proposed for live metadata and database contracts. Node PostgreSQL libraries fit a TypeScript workload that needs a scoped connection. | Read selected catalog data, generate client types and verify synthetic role behavior. App runtime data stays with its permitted roles. | Compare migration history with current constraints. Test application-specific data contracts and access gaps, not provider-native permissions. |
| GitHub Actions, `actions/checkout`, `actions/setup-node` | Actions and checkout in use for Go CI. Node setup optional for application checks and Node workers. The current workflow uses `actions/setup-go` for the CLI. | Trusted checks use exact revisions and owned runners. Workflows supply job state, scoped tokens, and reports. | Verify workflow revision, permissions, required check results, and artifact provenance. |
| GitHub App, `actions/create-github-app-token`, `octokit` | Proposed for authorized remote publication. The action fits CI and Octokit fits a separately authorized Node worker. | GitHub App scopes installation-specific short-lived rights. Publisher owns branch and draft creation within approved repos. | Exercise bot-created review, token expiry, missing trigger or approval, base refresh and unauthorized repository refusal. |
| OpenTofu CLI, `hashicorp/aws`, protected S3 backend, IAM trust | Proposed for explicitly owned AWS resources with a reviewed root and state backend. | OpenTofu owns planning, import, locks and state. AWS provider and backend implement resource operations and state retention. | Protected backend bootstrap and access, state version recovery, plan lock, logical move without replacement, and stale-plan rejection. |
| Score specification, `score-compose`, `score-go`, Docker Compose v2 | Optional for a workload requiring container composition. | Score describes services and resource requirements. Generator provisioners produce Compose. Compose runs the services. Reuse `score-go` through the generator or verify a direct adapter against it. | Compare generated state, commands, mounts and identities, ensure one database owner, then verify functional readiness and cleanup. |
| AWS CLI v2, AWS SDK v3 with `@aws-sdk/client-sts`, `@aws-sdk/client-sqs`, `@aws-sdk/client-lambda` | Proposed for the AWS workload and its reads. | AWS credential chain and temporary roles supply identity. Named clients handle identity, queue send and function operations. | Verify AWS account/Region, Vercel OIDC claims, scoped API permissions, canary and denied cross-environment access. |
| AWS IAM, Lambda, SQS, CloudWatch, EventBridge and SAM CLI | Proposed for the asynchronous export and selected test or monitoring profiles. | IAM is the trust boundary. SQS and Lambda own delivery, retries and execution. CloudWatch/EventBridge can supply scoped native events. SAM can exercise handler code. | Synthetic handler inputs, visibility/retry and DLQ checks, duplicate job handling and isolated live canary. Show real telemetry access and test cost. |
| Next.js instrumentation, `@vercel/otel`, `@opentelemetry/api`, OTLP, OpenTelemetry Collector, Grafana Cloud Alerting | Proposed for instrumented and monitored profiles. Collector and backend are selectable. | Emit release and request context, transport filtered signals, retain telemetry and evaluate alerts. Crake correlates with trusted resources and controls investigation. | Check redaction, sampling, ingest and export limits, receipt and retention, signed delivery, deduplication and independent notifications during worker downtime. |
| Linux, Docker, OpenSSH, SQLite including `node:sqlite` for a Node worker | Optional dedicated worker path for network, duration, inference, or persistent job needs. The store and language bindings depend on the actual worker. | Pinned worker runtime, restricted access, transactional job claims, operation keys and tested backups. Shared queue/store coordinates multiple hosts as needed. | Prove isolation, DNS and egress, durable lease/restart recovery, backups and restarts without duplicate writes. |

See the relevant technical notes for supported interfaces and readiness requirements. [Anthropic SDK](https://github.com/anthropics/anthropic-sdk-typescript) · [node-postgres](https://node-postgres.com/) · [Supabase type generation](https://supabase.com/docs/guides/api/rest/generating-types) · [Database tests](https://supabase.com/docs/guides/database/testing) · [GitHub App token action](https://github.com/actions/create-github-app-token) · [Octokit](https://github.com/octokit/octokit.js) · [SQLite transactions](https://www.sqlite.org/lang_transaction.html)

## Alternatives and existing owners

An existing owner’s supported interface can supply evidence without handing Crake write authority. These are evaluation candidates for existing projects, not additional runtimes to install by default.

| Alternative | Useful when | Keep or verify |
| --- | --- | --- |
| Pulumi and Automation API | The project already owns a stack in Pulumi or needs component outputs. | Keep that pipeline and state. Evaluate an explicit adapter when existing outputs lack evidence. Verify stack IDs, outputs and plan visibility. |
| AWS CDK and CloudFormation | Constructs and stack changes are already the desired-state authority. | Preserve stack ownership and review logical IDs and actual replacement effects of a refactor. |
| SST | An SST project uses stage-aware linking and function permissions. | Read selected stage and deployed links, preserve the release owner, and verify consumer permissions. |
| Crossplane | A live cluster owns resources through compositions and reconciliation. | Propose changes to declared resources. Identify the controller and verify resulting children through reads. |
| Humanitec and Stellwerk | An existing installation owns rule-based resource selection and orchestration. | Use a version-matched supported client. Verify the binding and leave control with the existing orchestrator. |
| Backstage and Dev Containers | Existing catalog or scaffolding conventions, ownership hints, or a reproducible workspace | Treat catalog data as leads and review template and lifecycle hooks before executing. |
| Dagger and LocalStack | Repeatable service-backed checks or AWS substitution where test fidelity is documented. | Measure whether they address demonstrated divergence. Verify which behaviors differ from AWS, credential isolation, coverage and cleanup. |
| LangGraph, MCP and FastMCP | A model workflow needs resumable orchestration or a supported client transport beyond the shared operation interface. | Keep authorization and evidence checks in the core. Verify scoping, restart semantics, and client input trust. |
| Steampipe Export and Cartography | Provider inventory breadth or relationship evidence exceeds native reads. | Research candidates. Compare inventory coverage, freshness, access scopes and false connections. |
| Better-T-Stack, Supabase pg-toolbelt, pg-delta | Template generation or schema comparison needs exceed the upstream starter and provider reads. | Research candidates. Verify generated changes, ownership, migration fidelity and the narrow target. |

Before adopting a tool, document the failing use case it addresses, compare evidence from the existing path, and name its maintenance and version owner. Preserve provider authority and keep every additional runtime scoped to the profiles that use it. [Pulumi Automation API](https://www.pulumi.com/docs/iac/concepts/automation-api/) · [CDK identifiers](https://docs.aws.amazon.com/cdk/v2/guide/identifiers.html) · [SST linking](https://sst.dev/docs/linking) · [Crossplane compositions](https://docs.crossplane.io/latest/composition/compositions/) · [Humanitec resource graph](https://developer.humanitec.com/platform-orchestrator/docs/platform-orchestrator/resources/resource-graph/) · [Stellwerk API](https://docs.stellwerk.dev/platform-orchestrator/docs/reference/api-specification/) · [Backstage templates](https://backstage.io/docs/features/software-templates/writing-templates/) · [Dev Container specification](https://github.com/devcontainers/spec/blob/main/docs/specs/devcontainerjson-reference.md) · [Dagger services](https://docs.dagger.io/using/services/) · [LangGraph persistence](https://docs.langchain.com/oss/javascript/langgraph/persistence) · [MCP transports](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports)

## Open decisions and measurement

| Decision | Evidence to collect |
| --- | --- |
| Model adapter and tool loop | Same cases for static discovery, local inference and approved hosted options. Measure cost, evidence accuracy, repeated runs and repository exposure. |
| Worker hosting and storage | Start-up time, network and private-service access, runtime and residency needs, authentication, recovery and restore tests. |
| Monitoring scope | Availability, retention and price of native sources, app instrumentation effort, end-to-end delivery, routing accuracy, and cost and pause behavior. |

Track time from installation to first correct explanation and first passing check, separately for new and existing apps. Measure precision of confirmed relationships, unresolved gaps, auth steps, downloads, network calls, billable resources, cleanup success and cost. For repairs record reproducibility, accepted changes, false fixes, correct investigations without a patch, time to diagnosis and verified closure. For safety, trial denied writes, secret exclusion and duplicate deliveries. Report gaps and false results explicitly in the release evidence.
