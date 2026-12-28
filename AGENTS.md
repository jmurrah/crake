# Crake contributor guidance

[ROADMAP.md](ROADMAP.md) defines the planned delivery order for the Go CLI.

## Implementation and review

Keep changes within the requested scope. Use [Idiomatic Go](.agents/skills/go/SKILL.md) for Go work and [Crake Go CLI](.agents/skills/crake-go-cli/SKILL.md) for CLI and scaffold behavior. Crake's specific rules take precedence over generic examples. Respect the Go version in `go.mod`.

- Start with a direct implementation. Introduce packages, interfaces, dependencies and configuration only for a current need.
- Follow the [Crake project layout](.agents/skills/crake-go-cli/SKILL.md#project-layout). Keep startup in `cmd/crake`, command handling in `internal/cli`, and app creation in `internal/scaffold`. Keep tests and constants in their owning packages.
- Give behavior-defining literals descriptive names and put them in the constants file for their concern.
- Validate external input once. Eliminate redundant work before removing error checks. Return errors directly when they already explain the failure. Add context only when it helps the caller act.
- Before finishing each implementation or PR, run a separate [simplification pass](.agents/skills/simplify-crake/SKILL.md) on the change. Keep reviews read-only unless edits were requested.

## Standing project rules

- When the user establishes a standing project rule, record it here in the same change. Update any affected docs or skills that conflict with it.
- Use the official upstream initializer for each supported framework. Let it own the starter files, dependency versions, lockfiles, and app ignore rules. Crake should add only files or changes required by an explicitly requested feature.
- Treat the upstream initializer's exit status as the result of app generation. Report initializer failures and return a nonzero exit code. Crake's default checks exercise its Go code and CLI contract. Generated app install and build checks belong to the generated app.
