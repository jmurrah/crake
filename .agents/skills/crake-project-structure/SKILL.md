---
name: crake-project-structure
description: Research existing tools before implementing reusable behavior in Crake, and choose ownership and dependency boundaries for commands, frameworks, app workflows, and integrations.
---

# Crake project structure

Start with the [architecture map](../../../ARCHITECTURE.md#cli-and-workflow-boundaries). Trace the actual caller and decide who owns the behavior, state, and tests before creating or moving files.

## Research before implementation

1. State the exact behavior to reuse and its constraints. Include existing caller behavior, Go version, macOS and Windows support, and any side effects that matter.
2. Search the checkout, dependency register, and adopted modules first. Check Go's standard library and the upstream tool's supported API, SDK, or command. Search the relevant package registry or established repositories if those options leave a gap. Search available agent skills when the work calls for a reusable agent workflow.
3. Compare credible options on the specific operation, supported versions, maintenance, licensing, dependencies, and ownership cost. Verify fit with the upstream docs or a small isolated test. Use the existing capability directly when it fits. Add a thin adapter for Crake-specific policy or formatting. Implement custom machinery only for a concrete gap.
4. For a material choice, record the selected tool or the reason for custom code in the change and update the [dependency register](../../../docs/dependencies.md) when the decision will matter again. Keep the search brief for routine work. Expand it when Crake would otherwise own a durable parser, protocol, UI framework, or similar mechanism.

Public references include [ECC search-first](https://github.com/affaan-m/ECC/blob/main/skills/search-first/SKILL.md) for discovery and [Evaluate Existing Solutions](https://github.com/citypaul/.dotfiles/blob/main/claude/.claude/skills/evaluate-existing-solutions/SKILL.md) for build-versus-adopt decisions.

## Place new code by ownership

| Responsibility | Location |
| --- | --- |
| Process startup, signals, and exit | `cmd/crake` |
| CLI dispatch, global help, and exit codes | `internal/cli` |
| Command arguments, prompts, and terminal output | `internal/cli/commands/<command>` |
| Shared app destinations and file operations | `internal/scaffold` |
| Official initializer and generated project layout | `internal/scaffold/frameworks/<framework>` |
| App-specific provisioning, bindings, templates, and recovery receipts | `internal/scaffold/providers/<provider>` |
| External service identity, authentication, APIs, CLI subprocesses, and response handling | `internal/integrations/<name>` |

The CLI calls the relevant workflow or integration operation. App workflows compose framework packages and integrations. Framework packages can use shared scaffold operations. Integrations stay independent of the CLI and scaffold so other workflows can reuse them.

Use the external system as the package boundary. AWS or GCP can each own capabilities across infrastructure, databases, secrets, and telemetry. Split by service once real callers justify it. A new adapter belongs under integrations as soon as there is a supported operation to implement. Add an app workflow only when the integration participates in app setup or deployment. Keep discovery, observability, and other cross-system coordination with the workflow that owns it. See the [integration catalog](../../../docs/integrations.md#integration-scope).

A frontend framework gets a sibling of `nextjs` when it has an official initializer and a supported app workflow. Keep private templates with the workflow that produces them. For example, Supabase owns its migration and the route that reads its fixture. Next.js owns resolution of the App Router directory.

## Check the boundary

- Name the first caller, package owner, data or resources touched, and observable result. Keep the package's API as small as those callers need.
- Keep tests and constants with their owning code. CLI contract tests can stay beside the dispatcher when they exercise the real command entry point.
- After a move, check imports, embed paths, and documentation links. Preserve command arguments, exit codes, generated paths, and recovery formats during a layout-only change.
- For Go behavior and verification, use [Crake Go CLI](../crake-go-cli/SKILL.md). If a change revises the ownership model, update this skill and the architecture map together.
