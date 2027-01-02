# Code organization standards

These standards apply to existing and new Crake-owned code, tests, scripts, and workflow configuration. Preserve the observable contract during structural refactors. Package ownership remains in the [architecture map](../ARCHITECTURE.md); verification remains in [development and verification](development-and-verification.md).

## Files and definitions

Use consistent names inside each owning Go package. Create a file only when it has an actual responsibility.

| File | Contents |
| --- | --- |
| `constants.go` | All explicit constant declarations, including single-use constants; stable flags, identifiers, usage strings, paths, URLs, environment names, defaults, limits, timeouts, permission modes, status values and presentation tokens. |
| `types.go` | Named type declarations only: structs, interfaces, aliases, enums and nontrivial API request/response shapes. Methods stay in the implementation files. |
| `variables.go` | Shared package variables that do not belong to a specific definition or implementation file. Keep genuinely file-specific package variables at the top of that file. |
| `errors.go` | Sentinel errors that callers identify. One-off diagnostic messages stay at the error site. |
| `validation.go` | Compiled patterns, validation functions and shared domain predicates. |
| `options.go` or a domain-specific definition file | Static option lists, mappings, lookup tables and categorical labels. Keep runtime values and question order with their callers. |
| `constants_test.go`, `types_test.go` | Test-only named constants and types, when needed. |
| `*_test.go`, `testdata/` | Behavior tests and checked-in fixture files in the owning package. |

Use only one authoritative definition for a shared value or condition. Keep the smallest useful scope; do not create a repository-wide constants or types package, export names without a caller, or add configuration switches merely to expose constants. Keep local computed values with their usage. Keep obvious syntax (empty strings, nil, booleans, loop indices, separators), one-off diagnostic text, serialization field names, and independent test expectations inline. Simple anonymous test tables and structural language types, such as `struct{}` signals, do not need named types. Keep complete static tables in their definition files rather than creating a separate constant for each table cell.

## Implementation

- Organize functions by responsibility in the existing package. Keep orchestration readable in execution order. Prefer named fields in nontrivial struct literals and descriptive names over unexplained positional values.
- Keep shared business rules and matching conditions in the owning package. Use one function for a genuinely shared condition; do not extract every trivial single-use comparison. Keep distinct validation, terminal capabilities and provider authorization decisions separate.
- Group large static lists and option definitions away from the functions that consume them. Avoid mutating shared definition tables or introducing shared runtime state. Pass mutable UI options as independent copies when the library can retain or modify them.
- Use direct calls, early returns and actionable errors. Avoid pass-through wrappers, generic helper dumping grounds, speculative abstractions, redundant operations and configuration knobs. Research reuse as specified in [contributor guidance](../AGENTS.md#before-implementation).
- Comments explain nonobvious decisions, provider constraints or invariants. Do not narrate obvious statements. Preserve distinct observable outcomes and current platform support.

## Workflows, scripts and assets

- Keep all Crake-owned YAML declarative. A `run` step may contain one short, direct command; otherwise call a separate checked-in script. No multiline embedded execution logic or compound commands disguised as a one-liner.
- Keep CI scripts in `scripts/ci/` and release scripts in `scripts/release/`. Use Bash and explicit `shell: bash` in workflow steps. Use `set -euo pipefail` for Bash scripts, quote variables and paths, pass workflow inputs through arguments or environment variables, and preserve failure exits. Verify native Windows, macOS and Linux behavior when changing platform-sensitive code.
- Never embed shell script bodies in Go, including test stand-ins. Place each script in its owning `testdata/` or script directory and copy it to a temporary executable path as necessary. POSIX fixtures may use `sh`; preserve platform-specific skips until native evidence exists.
- Store substantial SQL, generated source, static JSON/YAML fixtures, and templates in their native files. Embed resources with `go:embed` when required by a single-binary distribution. Keep small protocol payloads as typed Go values rather than creating unnecessary template files.
- Do not extract or rewrite third-party metadata, dependency files, or generated project contents simply for local style consistency.

## Review

Review the full diff, including new files and removed definitions. Check for misplaced named constants/types, embedded scripts, repeated values and predicates, unclear positional literals, large inline tables, obsolete references, and accidental changes to user-visible behavior or persisted state. Keep test expectations independent of implementation constants, test Crake's contracts rather than upstream internals, and preserve distinct failure cases. Enforce these rules through agent instructions and PR review; no custom structural lint framework is required.
