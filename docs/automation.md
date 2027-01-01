# Automation and observability

Future design: these capabilities are not implemented by the current CLI.

Investigations reuse the same project bindings, authorized evidence and protected release routes as the developer workflow. Keep manual, scheduled, and event-triggered operations on explicit targets and give each caller its own authority.

## Read-only assisted discovery

Use an optional model to follow imports, client creation, environment references, wrappers, and service operations across authorized roots. Start with static inventory and local type declarations. For a handler that calls a task helper, cite the handler, helper, binding and data expectation separately. A claim about the actual target needs its own provider or configuration evidence. Validate file references, paths, revisions, and quoted excerpts before saving. Retain the human decision separately from observed or tested behavior.

Expose bounded file listing, text search, excerpt retrieval, and sanitized inventory tools. Allow the developer to inspect outbound context and choose the model destination or retain an offline path. Limit files, bytes, calls, time, tokens and estimated spend. Stop cleanly and show coverage if a budget or access boundary is hit. Test a hidden wrapper, a misleading config name and a missing file in a second repository. Compare findings with static discovery. A vector database and an agent framework are optional designs only when an observed retrieval or orchestration need warrants them. [Client-side model tools](https://platform.claude.com/docs/en/agents-and-tools/tool-use/overview) · [TypeScript Compiler API](https://github.com/microsoft/TypeScript/wiki/Using-the-Compiler-API)

## Model and worker choices

Evaluate `@anthropic-ai/sdk` for a Claude pilot. The same bounded tool contract can support OpenAI through `openai`, Gemini through `@google/genai`, or Ollama through its local API. Choose an approved endpoint and scoped credential per run. Compare accuracy, exposure, cost, and reproducibility on the same fixture when evaluating any adapter. The model receives excerpts and returns claims or proposed patches. Core code enforces scope and validates its output.

| Execution option | Reasons to use it | Boundary and proof |
| --- | --- | --- |
| Developer's machine | Interactive investigation with a known checkout and visible consent | Run approved checks in an isolated context. Reproduce and verify without transmitting private source beyond the chosen scope. |
| Dispatched GitHub Actions | Managed on-demand investigation using the published Go CLI and a trusted workflow | Resolve the incident from provider metadata. The workflow event SHA may be different from the failed build. Verify patched base, isolated environment and separate publisher access. |
| Existing remote host | Private networks, long jobs, local inference, or residency requirements | Run a pinned worker image on Linux. Use restricted OpenSSH access if needed. Prove DNS, TLS, egress, isolation, limited access and restore behavior. |
| Provisioned cloud worker | A dedicated execution boundary with explicit ownership and lifecycle | Review host, network, roles, retention and cost through the existing infrastructure owner. Keep application and test code away from the host, signing keys and production credentials. |

The worker host and model provider choices remain open. A manual investigation can use provider and workflow receipts. Continuous activation adds monitoring and authenticated delivery with reset, pause, and recovery controls.

## Optional external agent access

Model calls made by Crake can use its bounded discovery tools directly. Consider Model Context Protocol (MCP) when a specific external client needs to call the same Crake operations. Expose a narrow read-only operation first, such as inspecting a reviewed binding or retrieving a redacted check result. Keep project, target, and evidence checks in the shared operation and apply the client's own scoped identity. The same boundary applies whether the client runs locally or connects to a remote host.

Before selecting an MCP implementation, demonstrate the external client workflow and verify that an unauthorized project is denied, secret values stay out of results, and the returned evidence matches the CLI's result. Keep publication and release authority in the existing workflow. See the [dependency register](dependencies.md#alternatives-and-existing-owners).

## Incident to tested repair

Record project, environment, component, time range, delivery ID, source, severity, correlation ID, deployment, revision and schema when available. Keep filtered evidence links. Resolve target identity from trusted mappings and handle free text, reports, and event payloads as input with no execution authority.

1. **Triage.** Deduplicate, classify, inspect recent changes and identify the affected app operation. Route availability and account issues to the provider or service owner when evidence supports that diagnosis.
2. **Collect.** Fetch selected traces, source, provider status, deployment and schema metadata and approved fixtures. Stop if credentials, access, cost or evidence are insufficient.
3. **Reproduce.** Check out the exact incident revision in an isolated environment and capture the smallest meaningful failure under a representative role. Keep a missing reproduction visible as a diagnostic result.
4. **Propose and verify.** Allow a bounded model loop with explicit tools, file paths, total cost, wall time and patch attempt limits. Stop repeated identical failures. Run the original failure and required checks on the proposed change and then on the intended repair base. Review infrastructure, database, workflow and privilege changes separately. A failed or weakened check blocks publication of a claimed fix.
5. **Review result.** A distinct publisher can independently verify the diff, allowed paths, intended base and evidence before an authorized draft. Route a documented investigation when there is no justified patch. A draft and review leave merge and release with their existing owners.

The reader, model and test executor, publisher, and release owner operate with separate identities. Treat transferred artifacts as untrusted. Display remote progress with run and PR links if publication was authorized. [Events and dispatch](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows) · [Workflow runs](https://docs.github.com/en/rest/actions/workflow-runs) · [GitHub App tokens](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-an-installation-access-token-for-a-github-app)

## Signals, alerts, and capability checks

Attach stable project, component, environment, source revision, deployment ID when known, timestamp, and correlation ID to operations and receipts. Put a compatible release marker in build metadata where a deployed app needs correlation. These fields support a useful capability report before adding application spans.

| Capability | Design choice and operating constraint |
| --- | --- |
| App instrumentation | Next.js instrumentation, `@vercel/otel`, and `@opentelemetry/api` for custom spans where needed. Attach service and release attributes and an operation class, with redaction at collection. |
| Telemetry transport | OTLP to an approved backend, optionally via OpenTelemetry Collector. Configure sampling, filtering, quotas, retry and export limits. Verify receipt end to end. |
| Native signals | Deployment and workflow events, authorized Supabase logs, CloudWatch and optional EventBridge. Query a bounded window. Report the actual availability, retention and cost of each source. |
| Monitoring backend | An example is Grafana Cloud Alerting. Map stable alert fingerprints to trusted services, set severities, grouping and cooldowns, and send only sanitized references to workers. |
| Incident dispatch | Verify sender and replay protection and record the delivery before acknowledging. Deduplicate duplicate, delayed and out-of-order events. Keep external paging independent of the investigation worker. |

A capability check should show concrete support or a gap for repository access, infrastructure discovery, database metadata, model execution, log forwarding, and app instrumentation. A signed-in account and a reachable worker are separate observations. Detect receiver or worker failures independently. Set dispatch, log ingestion, model, and spend budgets and support an operator pause. Budget exhaustion or a disconnected source is missing evidence about the error rate. Review actual provisioning and operating costs for the selected combination. [Next.js OpenTelemetry](https://nextjs.org/docs/app/guides/open-telemetry) · [Vercel OTEL](https://vercel.com/docs/otel) · [Collector resilience](https://opentelemetry.io/docs/collector/resiliency/) · [Supabase logs API](https://supabase.com/docs/reference/api/v1-get-project-logs) · [CloudWatch and EventBridge](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch-and-eventbridge.html) · [Grafana webhook](https://grafana.com/docs/grafana/latest/alerting/configure-notifications/manage-contact-points/integrations/webhook-notifier/)

## Durable jobs and recovery

An on-demand run can rely on workflow and provider receipts that support reconciliation. Event-driven processing requires durable ingress, verified delivery identity, replay protection and a path to find missed events. A single Linux worker that needs local persistence can evaluate SQLite with transactions, unique operation keys, time-bounded leases, WAL where appropriate, and tested backup and restore. For a Node host, evaluate `node:sqlite` against the chosen runtime version. The Go CLI has its local receipt and API state model. A multi-worker path needs shared durable queue and coordinated storage, with independently tested locking and recovery. Keep live database files outside Git. Use the same [remote recovery rules](release-and-recovery.md#recover-remote-work) for any side effect. [Webhook validation](https://docs.github.com/en/webhooks/using-webhooks/validating-webhook-deliveries) · [Missed webhooks](https://docs.github.com/en/webhooks/using-webhooks/handling-failed-webhook-deliveries) · [SQLite transactions](https://www.sqlite.org/lang_transaction.html) · [WAL](https://sqlite.org/wal.html) · [Backup API](https://www.sqlite.org/backup.html)

## Example incident after rollback

Production traffic reaches an older web build after rollback. A current database constraint rejects blank titles. Staging already validates titles and contains unrelated changes. Trusted policy designates a maintained production branch.

Resolve the active production deployment, source SHA, schema constraint and observed rejected write. Reproduce the bad case and a valid-title control with synthetic data on a disposable database. Compare main, staging and the authorized release base. Port the scoped validation and regression test onto the release base and verify access policies. The existing release owner deploys a human-approved fix. Verify the actual active build, allowed probe, representative traffic and error rates over the observation window before closing. Reopen when evidence is incomplete or errors persist. If evidence instead points to an outage, report the outage and missing reproduction without proposing a speculative code change.
