# Infrastructure and workloads

Future design: infrastructure adoption and workload orchestration are not implemented by the current CLI.

Crake records the relation between logical intent, an infrastructure address, and a provider ID. A logical name can change while its resource stays the same. An engine address can move without replacement. Resolve provider IDs from the selected owner and record them where an operation needs them.

## Ownership and lifecycle

Assign one authorized writer per managed aspect. An external team may own a Supabase project, the migration repository can own schema, Vercel can own hosting settings, and GitHub can own reviews. Discovery records observations. Reuse preserves ownership and adoption requires an explicit owner change.

| Operation | Required evidence |
| --- | --- |
| Create | Account and target, scope, plan, cost, retention, cleanup owner, and recorded returned identity. Check prior receipts before retrying. |
| Observe or reuse | Exact ID, scope and existing owner. |
| Adopt or transfer | Verified current owner, suspended competing writes, recovery point, supported import or transfer, and reviewed plan before updates. |
| Rename or move | Preserve logical identity and use engine move semantics. Stop on unexpected replacement. |
| Update or rotate | Identify consumers, verify rollout to each, then retire the old value under policy. |
| Replace or delete | Review dependents, backup or explicit data-loss decision, verified recovery and separate authorization. Missing intent alone carries no destruction authority. |
| Disconnect | Remove Crake bindings and revoke automation access. Destruction and state removal each require their own owner action. |

Conflicting roots or unknown authority block mutation. Use a lock from the release owner or state backend for writes across multiple operators. [OpenTofu state moves](https://opentofu.org/docs/cli/commands/state/mv/) · [OpenTofu import rules](https://opentofu.org/docs/cli/commands/import/)

## OpenTofu and existing infrastructure engines

For explicitly OpenTofu-managed resources, use the executable and its init, validate, dependency lock, plan, apply and import semantics. The engine owns state, providers, resource ordering and import bindings. The AWS example proposes the `hashicorp/aws` provider from the OpenTofu registry and a protected S3 backend. Review backend, workspace, cloud account, state access, tested locking and version recovery. Bootstrapping the backend is a distinct operator action.

- Pin trusted executable, module, and provider sources. Planning, provider plugins, and external data sources can execute code, so use an isolated trusted environment.
- Inspect machine-readable plan output. Map addresses to owners and summarize drift, deletions, replacements, IAM changes, cost exposure, and unknown effects for review. Restrict raw plan, state, and saved artifacts.
- Bind approval to the exact saved plan and baseline. Recheck under the lock, apply through the designated owner, and independently verify. Exercise a queue plan, logical rename without replacement, stale plan, and a competing writer.
- Existing Terraform, Pulumi, CDK, CloudFormation, or other stacks retain their owner, state, and pipeline. Crake integrates through supported outputs, plans and evidence. Use inspection-only scope when the owner cannot verify the proposed action.

The first hosted app path uses the providers directly. Introduce infrastructure-engine ownership where a named managed resource and reviewer require it. [OpenTofu CLI init](https://opentofu.org/docs/cli/commands/init/) · [Provider locks](https://opentofu.org/docs/language/files/dependency-lock/) · [S3 state backend](https://opentofu.org/docs/language/settings/backends/s3/) · [State locking](https://opentofu.org/docs/language/state/locking/) · [Plan JSON](https://opentofu.org/docs/internals/json-format/) · [Apply saved plan](https://opentofu.org/docs/cli/commands/apply/)

## Score and Compose

| Tool | Owns | Crake checks |
| --- | --- | --- |
| Score specification | Portable workload containers, ports and resource references | Project, intended environment, actual provider bindings, authority and tests |
| `score-go` | Resource identity, shared-declaration conflicts and reference ordering | Use generator semantics for supported declarations. Add a separately versioned Go adapter only if direct semantics are needed and compare it with the pinned generator. |
| `score-compose` | Compose generation via provisioner recipes and local state | Select reviewed recipes and pin the generator. Inspect generated commands, mounts, ports and volumes before running. Keep project and environment resource namespaces distinct. |
| Docker Compose v2 | Service startup, configured dependency order, and service health | Verify functional app readiness and track who owns temporary containers, networks and volumes. |

Start from services with an established local owner. Reuse the scoped Supabase test instance for auth and migrations when it fits. Generate Score configurations from the approved workload set in isolation, with explicit execution authorization because provisioners can run commands. Protect generated state and secrets. Crake verifies cross-owner bindings and rollout order while each engine orders its own resources. [Score specification](https://docs.score.dev/docs/score-specification/score-spec-reference/) · [score-go](https://github.com/score-spec/score-go) · [score-compose provisioners](https://docs.score.dev/docs/score-implementation/score-compose/resources-provisioners/) · [Score local state](https://docs.score.dev/docs/score-implementation/local-state/) · [Compose](https://docs.docker.com/reference/cli/docker/compose/up/)

## AWS export workload design

A Next.js server accepts an export request and enqueues a job ID in SQS. A Lambda consumes the payload, validates it and records a synthetic result. An extension can update an export row through a distinct Supabase workload credential. This application worker serves user jobs. The [repair worker](automation.md) serves engineering investigations.

- **Account.** Resolve the AWS credential chain and verify account and Region with STS `GetCallerIdentity`. Keep reader, sender, consumer and deployer identities separate. Register all participating repositories before enabling the database write.
- **Sender.** Use Vercel OIDC with AWS IAM trust scoped to the intended team, project, and environment. Give the server action permission to send only to the intended queue. Keep queue rights and AWS credentials server-side.
- **Queue and Lambda.** Use the existing engine or the OpenTofu AWS provider. Check compatible Region, event source mapping, message schema, retry and visibility timeout, dead-letter handling, and duplicate processing. Scope runtime grants to the specific resources.
- **Consumer and database.** Verify repeated job IDs cause one business effect. Test invalid input, retries, and failure paths. Confirm Supabase project, schema, status values, nullability and permissions with the exact runtime role before routing writes.
- **Evidence.** Start with synthetic events and explicit fake dependencies. AWS SAM CLI can run handler code locally with isolated networking. Send a canary to a disposable AWS queue to verify the actual delivery and result. Use messaging trace attributes where useful and clean up only owned fixtures.

AWS CLI v2 and AWS SDK for JavaScript v3 are the design's tools for the TypeScript workload, with `@aws-sdk/client-sts`, `@aws-sdk/client-sqs`, and `@aws-sdk/client-lambda` for scoped API operations. Dedicated AWS log access is a separate capability. GCP and other providers can use the same adapter contracts when selected. [AWS credential chain](https://docs.aws.amazon.com/sdk-for-javascript/v3/developer-guide/setting-credentials-node.html) · [STS identity](https://docs.aws.amazon.com/STS/latest/APIReference/API_GetCallerIdentity.html) · [Vercel OIDC for AWS](https://vercel.com/docs/oidc/aws) · [Lambda and SQS](https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html) · [Event source configuration](https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-configure.html) · [Lambda tests](https://docs.aws.amazon.com/lambda/latest/dg/testing-guide.html) · [Messaging spans](https://opentelemetry.io/docs/specs/semconv/messaging/messaging-spans/)
