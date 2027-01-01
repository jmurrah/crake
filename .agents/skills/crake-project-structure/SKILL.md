---
name: crake-project-structure
description: Research existing tools before implementing reusable behavior in Crake, and choose ownership and dependency boundaries for commands, frameworks, app workflows, and integrations.
---

# Crake project structure

Start with the [architecture map](../../../ARCHITECTURE.md#cli-and-workflow-boundaries). Trace the actual caller and decide who owns the behavior, state, and tests before creating or moving files.
Split large files by responsibility within their existing package before adding packages or abstractions. Add a boundary only for a current caller and distinct responsibility.

## Research before implementation

1. State the exact behavior to reuse and its constraints. Include existing caller behavior, Go version, macOS and Windows support, and any side effects that matter.
2. Search the checkout, dependency register, and adopted modules first. Check Go's standard library and the upstream tool's supported API, SDK, or command. Search the relevant package registry or established repositories if those options leave a gap. Search available agent skills when the work calls for a reusable agent workflow.
3. Compare credible options on the specific operation, supported versions, maintenance, licensing, dependencies, and ownership cost. Verify fit with the upstream docs or a small isolated test. Use the existing capability directly when it fits. Add a thin adapter for Crake-specific policy or formatting. Implement custom machinery only for a concrete gap.
4. For a material choice, record the selected tool or the reason for custom code in the change and update the [dependency register](../../../docs/dependencies.md) when the decision will matter again. Keep the search brief for routine work. Expand it when Crake would otherwise own a durable parser, protocol, UI framework, or similar mechanism.

Public references include [ECC search-first](https://github.com/affaan-m/ECC/blob/main/skills/search-first/SKILL.md) for discovery and [Evaluate Existing Solutions](https://github.com/citypaul/.dotfiles/blob/main/claude/.claude/skills/evaluate-existing-solutions/SKILL.md) for build-versus-adopt decisions.

## Place new code by ownership

- Use the [architecture ownership map](../../../ARCHITECTURE.md#cli-and-workflow-boundaries) as the authority for package boundaries. Keep CLI presentation, app generation, provider calls, and workflow coordination with their named owners. Use the [integration catalog](../../../docs/integrations.md#integration-scope) for provider scope.
- Put guided init orchestration, recovery receipts, and confirmed cloud cleanup in `internal/workflows/initproject`. Keep generated Supabase browser client files and public `.env.local` settings in `internal/scaffold/providers/supabase`; the workflow installs the SDK and coordinates provider readiness and hosting. See [guided init](../../../docs/init-onboarding.md) and [Supabase](../../../docs/providers/supabase.md#supported-today).
- Keep private templates with the package that produces them. Add a framework or integration package only for a supported operation with a distinct owner and caller.

## Check the boundary

- Name the first caller, package owner, data or resources touched, and observable result. Keep the package's API as small as those callers need.
- Keep tests and constants with their owning code. CLI contract tests can stay beside the dispatcher when they exercise the real command entry point.
- After a move, check imports, embed paths, and documentation links. Preserve command arguments, exit codes, generated paths, and recovery formats during a layout-only change.
- For Go behavior and verification, use [Crake Go CLI](../crake-go-cli/SKILL.md). If a change revises the ownership model, update this skill and the architecture map together.
