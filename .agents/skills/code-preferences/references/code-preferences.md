# Code preferences

Apply these preferences to new and changed code. Follow the repository's existing architecture, language conventions and explicit requirements. Keep behavior stable during structural refactors. Use the smallest organization that makes definitions and responsibilities easy to find.

## File organization

Create files when they have a responsibility. Keep related code in its owning package or module.

For Go packages, use these names where applicable:

| File | Contents |
| --- | --- |
| `constants.go` | Named constants, including single-use constants. Group flags, identifiers, usage strings, paths, URLs, environment names, defaults, limits, timeouts, permission modes and presentation tokens. |
| `types.go` | Named types only, including structs, interfaces, aliases and API request and response shapes. Keep methods with their behavior. |
| `variables.go` | Shared package variables without a more specific home. Keep genuinely file-specific package variables at the top of their owning file. |
| `errors.go` | Sentinel errors that callers identify. |
| `validation.go` | Compiled patterns, validation functions and shared domain predicates. |
| `options.go` | Static choices, mappings and lookup tables. Keep runtime values and workflow order with their callers. |
| `constants_test.go`, `types_test.go` | Test-only named constants and types, when needed. |
| `*_test.go`, `testdata/` | Behavior tests and checked-in fixtures. |

Use equivalent conventions in other languages. Keep constants and types easy to locate without creating empty files or repository-wide collections. Keep computed values local. Obvious syntax such as empty strings, booleans, loop indices, serialization tags and independent test expectations can remain inline. Anonymous structures used as signals and small test tables do not need named types. Keep static tables together without naming every cell.

## Functions and naming

- Give each function one clear responsibility. Arrange orchestration in execution order and keep related functions together.
- Prefer early returns and direct calls. Extract meaningful shared rules and matching conditions into their owner. Keep trivial one-off comparisons local.
- Use descriptive names and consistent terminology across code, documentation and commands. Name booleans for the condition they represent.
- Prefer named fields in nontrivial struct literals and clear arguments where positional values or booleans are ambiguous.
- Avoid generic helper files, pass-through wrappers and speculative interfaces. Split by responsibility without imposing arbitrary line limits.

## Dependencies and state

- Search the repository, standard library, existing dependencies and supported upstream interfaces before implementing reusable behavior. Evaluate new libraries for the concrete need, maintenance, compatibility and ownership cost.
- Record durable dependency decisions once. Add dependencies and configuration options when a current caller needs them.
- Keep one authoritative source for each value. Persist only state that cannot be safely derived. Keep credentials separate from application configuration and out of logs.
- Keep provider or transport types separate from internal domain types when their responsibilities differ. Avoid shared mutable state. Copy option lists when a consumer may modify them.

## Errors and validation

- Validate external input at the appropriate boundary. Share meaningful validation rules across callers.
- Handle errors where recovery is possible. Otherwise propagate them with useful context and preserve their causes when callers need to inspect them.
- Report failures once at the appropriate boundary. Avoid silent fallbacks and duplicate checks that protect no distinct outcome.
- Keep one-off diagnostic text at the error site. Centralize reusable messages and identifiable sentinel errors when useful.

## Scripts, workflows and assets

- Keep YAML workflows declarative. A short direct command may stay inline. Put longer logic in a checked-in script and call it from the workflow.
- Use Bash for workflow scripts where supported, with explicit shell selection, strict error handling and quoted paths. Pass inputs through arguments or environment variables.
- Keep shell script bodies in separate files, including test stand-ins. Copy fixtures to temporary paths when execution requires it.
- Store substantial SQL, generated source, static JSON or YAML fixtures and templates in their native files. Embed resources when distribution requires it. Keep small typed protocol payloads in code.
- Leave third-party metadata and generated project contents under their existing ownership.

## Testing and review

- Test observable behavior and distinct failure or recovery outcomes. Prefer representative cases over exhaustive combinations of upstream options.
- Keep fixture setup readable and expectations independent of production constants. Avoid unnecessary mocks, duplicate assertions and tests that only verify a dependency's own behavior.
- Separate local stand-in evidence from live integration evidence. Preserve platform-specific coverage and report gaps.
- Use [Google’s code review guide](https://google.github.io/eng-practices/review/reviewer/looking-for.html) to check design, correctness, complexity, tests, naming, comments and documentation. Prefer actionable findings with a location, impact and proposed direction; distinguish required fixes from optional suggestions.
- Review the full diff, including new files. Preserve behavior, compatibility and persisted formats during structural changes unless a behavior change is requested.
- Run relevant formatting, tests and static checks. Enforce organization through contributor guidance and review. Add automated structural checks when requested or justified by a demonstrated need.

## Documentation and comments

- Maintain one authoritative home per decision. Link to it from other documents and remove superseded instructions.
- Distinguish implemented behavior from future work. Keep architecture and examples aligned with current callers.
- Comments should explain nonobvious reasons, constraints and invariants. Avoid narrating self-explanatory code.
