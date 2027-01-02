---
name: crake-project-structure
description: Research existing tools before implementing reusable behavior in Crake, and choose ownership and dependency boundaries for commands, frameworks, app workflows, and integrations.
---

# Crake project structure

Apply the reusable [project structure](../project-structure/SKILL.md) and [code preferences](../code-preferences/SKILL.md). Start with the [code map](../../../internal/README.md) and [architecture boundaries](../../../ARCHITECTURE.md#cli-and-workflow-boundaries). Trace the actual caller and owner before creating or moving files.

## Research before implementation

1. State the required behavior, existing caller, Go version, supported platforms, and side effects.
2. Search the checkout, [dependency register](../../../docs/dependencies.md), and adopted modules. Check Go's standard library and the upstream tool's supported API, SDK, or command before considering custom code. Search maintained packages when those leave a gap.
3. Verify a candidate against the operation and supported versions. Use it directly when it fits; add a thin Crake adapter only for current policy or formatting. Record material reuse or custom-code decisions in the dependency register.

Public references include [ECC search-first](https://github.com/affaan-m/ECC/blob/main/skills/search-first/SKILL.md) for discovery and [Evaluate Existing Solutions](https://github.com/citypaul/.dotfiles/blob/main/claude/.claude/skills/evaluate-existing-solutions/SKILL.md) for build-versus-adopt decisions.

## Place new code by ownership

- Use the [code map](../../../internal/README.md) for current package ownership and the [architecture decisions](../../../ARCHITECTURE.md#cli-and-workflow-boundaries) for system boundaries. Keep CLI presentation, app generation, provider calls, and workflow coordination with their named owners. Use the [integration catalog](../../../docs/integrations.md#integration-scope) for provider scope.
- Put guided init orchestration, recovery receipts, and confirmed cloud cleanup in `internal/workflows/initproject`. Keep generated Supabase browser client files and public `.env.local` settings in `internal/scaffold/providers/supabase`; the workflow installs the SDK and coordinates provider readiness and hosting. See [guided init](../../../docs/init-onboarding.md) and [Supabase](../../../docs/providers/supabase.md#supported-today).
- Keep private templates with the package that produces them. Add a framework or integration package only for a supported operation with a distinct owner and caller.

## Check the boundary

- Name the first caller, package owner, data or resources touched, and observable result. Follow the reusable [project structure](../project-structure/SKILL.md) and [code preferences](../code-preferences/SKILL.md) for file and package organization.
- After a move, check imports, embed paths, and documentation links. Preserve command arguments, exit codes, generated paths, and recovery formats during a layout-only change.
- For Go behavior and verification, use [Crake Go CLI](../crake-go-cli/SKILL.md). If ownership changes, update the code map and affected package guides; update architecture decisions when system boundaries change.
