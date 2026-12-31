# Project model and evidence

The core compares reviewed project intent with current evidence for an explicit project, environment, and source revision. It explains discrepancies and can produce a proposal for an authorized change. Local CLI, CI, and worker callers use the same semantics with their own access.

## Operation contracts

| Operation | Contract |
| --- | --- |
| Setup and doctor | Check tools, account, target, and required access. Offer sign-in only when needed. Give CI an actionable missing-prerequisite result. |
| Init and connect | For new apps, separate destination validation and review from file writes and authorized provisioning. For existing apps, propose bindings and show a diff before saving accepted intent. |
| Inspect and explain | Read scoped configuration and evidence. Return paths, relationships, conflicts, unknowns and affected consumers. Support an offline path. |
| Sync and validate | Refresh selected provider facts or check known requirements. Compare scope and revision. Return drift or gaps for review. |
| Dev, test, and stop | Execute named developer checks in an approved profile. Record readiness, outcomes, and cleanup of run-owned resources. |
| Review and verify | Produce a redacted review report. Verify the selected deployment, source identity, and approved operation independently. Keep publication a separately authorized action. |
| Plan, approve, deploy, and promote | Resolve the existing owner, bind approval to an exact proposal, submit once, and verify. |
| Incident and repair | Investigate a scoped failure and produce evidence or a tested patch for review. A separate identity handles publication and the release owner controls deployment. |

An operation resolves caller, capability, project, target, and revision before dispatch. Its result carries status, evidence, coverage, exceptions, possible next actions, side effects, and a correlation ID. Version machine-readable results independently of text output if a caller depends on them. A capability can be supported, unavailable, unauthorized, or unverified. Use plain calls and test fixtures for the current Go workflow. Contracts, adapters, checks, and jobs can become modules as those responsibilities appear. Register tested capabilities explicitly.

## Proposed manifest

The design proposes one reviewable `platform.yaml` with restricted YAML 1.2 and JSON Schema 2020-12. The Go parser and validator are open choices. Preserve comments and show the diff on rewrites. Treat duplicate keys, custom tags, aliases, path escapes, excessive input, and unknown major versions as errors. Keep check names declarative and resolve them to reviewed commands only at execution. Keep a compatibility test for any format migration.

| Record | Fields and reason |
| --- | --- |
| Project | Stable ID, display name, format version, owning repository. A rename preserves identity. |
| Repository | Host, stable repository ID or local label, component roots, selected default branch. Resolve the exact revision for each run and label working tree edits. |
| Component | Role, repository path, framework, declared inputs, and exposed interfaces. |
| Connection | Provider, account or team, project ID, allowed scope, authentication method name. Store references to secrets. |
| Environment | Logical name, selected connections, release source, repair base and promotion policy. Support user-chosen names. |
| Resource and owner | Logical resource, environment, provider identifier and designated owner for each managed aspect. Schema and hosting can have different owners. |
| Relationship | Consumer, operation, target, data expectations, source evidence and review status. |
| Check profile | Developer check name, working directory, dependencies, fixture class, timeout and allowed targets. |

A release executor reads trusted policy and allowed targets independently of the proposed manifest change. Use the same contract for stored intent, fixtures, and model-supplied claims if those features are enabled. [YAML 1.2](https://yaml.org/spec/1.2.2/) · [JSON Schema 2020-12](https://json-schema.org/draft/2020-12)

## Connections

The connections command reads `platform.yaml` in the selected project. The manifest contains a version, optional project identity, named connections, and an optional record of provider projects created for manual setup. Other proposed manifest sections remain future work. A present manifest is authoritative for this command. If it is absent, Crake reads the existing Supabase and Vercel Preview receipts from the local app.

Example `platform.yaml` with illustrative IDs and environment variable names

~~~yaml
version: 1
project:
  id: example
  name: Example
connections:
  database:
    provider: supabase
    project_id: abcdefghijklmnopqrst
    account: example-org
    auth_env: SUPABASE_ACCESS_TOKEN
    scope: [project-read]
  hosting:
    provider: vercel
    project_id: prj_Example
    account: team_Example
    auth_env: VERCEL_TOKEN
~~~

Keep `platform.yaml` safe to commit. Generated targets contain only a provider name, organization or team identifier, and project ID. A manually declared `auth_env` can name an environment variable. Provider tokens, passwords, keys, runtime values, and sign-in identities belong outside the manifest. Supabase's account is the organization slug when specified. Vercel requires the team ID. The optional `scope` describes intended access and does not grant or verify permissions. Default credential names are `SUPABASE_ACCESS_TOKEN` and `VERCEL_TOKEN`. If no token or explicit `auth_env` is supplied, live Vercel status can use the existing CLI session. Guided init writes configured targets under `connections`. Projects created for manual setup are recorded under `resources` with `provider`, `account`, and `project_id`. Crake resolves operational targets from `connections`. [Guided init](init-onboarding.md)

The reader rejects unknown fields, duplicate keys, aliases, anchors, custom tags, multiple documents, and files over 128 KiB.

Live status performs read-only project identity checks for Supabase and Vercel. Supabase also reports the provider's project status. Vercel verification confirms project and team access. Deployment readiness and application connectivity require the separate Preview smoke check. Unknown providers remain visible with an unsupported status. Missing credentials, denied access, invalid declarations, and failed checks are reported separately. No provider writes or sign-ins occur. The command returns a nonzero exit status when a live connection cannot be verified. Offline mode validates local configuration and reports it as configured without claiming live access.

Use the [Crake connections commands](../README.md#connections) from the project directory. `connections --offline` shows individual names, providers, and targets without contacting providers. `connections` checks all connections unless a connection name is supplied. The optional `--project` name resolves using the same directory rules as initialization. [Supabase project lookup](https://supabase.com/docs/reference/api/v1-get-project) · [Vercel project lookup](https://vercel.com/docs/rest-api/projects/find-a-project-by-id-or-name) · [YAML specification](https://yaml.org/spec/1.2.2/)

## Sources of authority

| Facts | Authority | What Crake retains |
| --- | --- | --- |
| Desired state, migrations, checks, and dependency locks | Selected Git revision and reviewed configuration | Ordinary checkout and explicit labels for uncommitted changes |
| Resources, schema observations, and deployments | Provider APIs and the owning infrastructure backend | Scoped observations with timestamp and optional disposable redacted cache |
| Checks, release approval, and published revisions | CI, reviews, and protected release owner | Run links, source and artifact identifiers, and filtered summaries |
| Work in progress | Supported local runtime, workflow run, or provider handle | Run ownership, reservation or receipt, and nonsecret recovery metadata |
| Credentials and runtime settings | Provider session, approved secret store, or host environment | Credential references and access evidence |

Git performs fetch, pull, push, merge, and conflict resolution. Crake sync refreshes provider observations and reports differences. A cold checkout can reconstruct the same result from the same inputs. Old evidence retains its original scope and timestamp. A cache is disposable; a deployment receipt, approval, or reservation belongs to the authority that can recover it.

## Existing-project discovery

1. Establish authorized roots, repositories, revisions, environments, and provider scopes. Report dirty files, shallow history, missing submodules or large files, excluded directories, inaccessible packages, and independently missing repositories.
2. Inspect safe text and structured declarations for app roots, package managers, migrations, workflows, IaC, endpoints, and candidate owners. Passive discovery reads files as data and confines path and symlink resolution to permitted roots. Hook execution, package installation, TypeScript plugins, framework startup, and IaC initialization belong to explicitly authorized execution.
3. Match approved provider IDs first. Follow imports, wrapper functions, configuration names, and local type declarations where available. Record a location and evidence class for each link. An environment variable name suggests intent and still requires evidence of its actual target.
4. Review proposals one relationship at a time. Allow acceptance, correction, rejection, or leaving a claim open. Recompute from the chosen revision and provider observations. Preserve declined suggestions unless new evidence warrants reopening them.

For compatibility, resolve the intended environment's reviewed binding intersected with caller permissions. Treat multiple matches as a review decision and require exact IDs before mutation. Evaluate identity, interface and operation, names and data types, nullability and defaults, role and RLS, runtime reachability and secret exposure, and ownership or downstream lifecycle impact. Report compatible within scope, incompatible with reasons, or unknown with the evidence needed. Unknown critical requirements block the affected release.

## Change detection

Compare the desired revision, current checkout, latest authorized observation, and last verified deployment as separate views. Choose the pair that answers the question. A promoted or rolled-back build can legitimately differ from the current checkout.

| Signal | Response |
| --- | --- |
| Changed application call or payload | Recheck changed files and known consumers. Reopen affected claims and rerun the relevant tests. |
| Console change or schema drift | Identify the owner and concrete difference. Show migration history and current schema separately. Propose a reviewed correction when needed. |
| Missing resource | Confirm exact lookup, identity, and access before declaring it absent. Preserve stateful resources during read-only sync. |
| Partial or old inventory | Preserve previous observations as unverified and report missing pages, repos, and permissions. |
| Active deployment changed | Resolve the domain's actual deployment and revision and recheck its database binding and schema. |

Bound reads by time, pagination, rate limits and scope. Retry safe reads with bounded backoff. Refresh after a manifest or account change or a broad refactor. Test an interrupted second inventory page and a later complete scan. The first result should report the gap, and the second should explain the change using stable IDs.
