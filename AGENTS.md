# Crake contributor guidance

## Response style

Use Caveman Ultra for every chat and work session in this project. The user has explicitly requested this mode. Read `/Users/jacobmurrah/.codex/skills/ultracave/SKILL.md` for its rules when available. If the skill is unavailable, use terse, direct language with all technical details intact. Keep paths, commands, errors, numbers and negations exact. Avoid filler and repetition.

Use normal, clear prose for security warnings, irreversible actions, questions, ambiguous instructions, and content written to files or sent outside chat. Resume Ultra afterward. If the user says `stop caveman` or `normal mode`, switch to normal for the current conversation. Apply this project default again in new chats unless the user overrides it.

## Before implementation

- Read the applicable sections in the [architecture map](ARCHITECTURE.md#read-by-change). Trace the existing caller, owner, authority, affected state and required evidence. Check the [roadmap](ROADMAP.md) to distinguish implemented features from future work.
- Research reuse before writing reusable behavior: search the checkout, [dependency register](docs/dependencies.md), existing modules, standard library and upstream interfaces. Evaluate maintained packages for a concrete gap. Reuse a proven fit; record durable decisions in the dependency register rather than repeating research in each PR.
- Prefer direct, idiomatic Go. Use [Go](.agents/skills/go/SKILL.md), [Crake Go CLI](.agents/skills/crake-go-cli/SKILL.md) and [project structure](.agents/skills/crake-project-structure/SKILL.md) for relevant work. Split large files by responsibility inside the same package; add packages, interfaces, configuration and dependencies only for a current need. Follow the Go version in `go.mod`.
- Follow the [code organization standards](docs/code-standards.md) for every new and existing file. They are authoritative over older file naming and inline-definition guidance in skills. Validate external input once, propagate actionable errors, and add context only when it helps the caller. Avoid duplicate operations, speculative fallbacks and wrappers.

## Standing project rules

- Follow [guided init](docs/init-onboarding.md) for setup choices, provider selection, recovery and ownership. Keep the single framework selector; each provider is selected once, with None meaning skip. Local app code is never deleted by Crake, including failed initialization. Only confirmed, recorded cloud resources may be deleted; temporary Crake bookkeeping can be removed.
- Use the official upstream framework initializer and let it own starter files, dependencies, lockfiles and app ignore rules. Disable upstream agent feedback and generate Crake's app guidance. Report initializer failure as failure. Add only files required by requested features.
- Keep command names and arguments provider-neutral. Keep provider authentication and protocol calls in the adapter, generated bindings in scaffold packages, and cross-provider orchestration and recovery records in the workflow. Persist only state that cannot be safely reconstructed; keep credentials and runtime settings out of the manifest.
- Pin and bundle provider CLIs and upstream documentation for each release as specified in [release packaging](docs/release-and-recovery.md#releasing-crake-with-managed-tools). Use `crake docs` and the local reference index for provider instructions. [Command reference](README.md#managed-tools-and-offline-docs)
- Follow the [terminal style guide](docs/terminal-style.md) and reuse its shared renderer. Keep output and installer feedback consistent. Link copyable commands in docs, replies and CLI guidance to the relevant original documentation. Before suggesting external installation or updates, detect the OS, relevant architecture, Linux distribution, available package manager and shell; link the matching official instructions. Never guess or silently install external tools. Local extraction of bundled tools is allowed.

## Documentation ownership

Maintain one authoritative home per decision; other files should link to it, not restate the contract.

| Home | Owns |
| --- | --- |
| [README](README.md) | Getting started, command examples and public capability overview |
| [ROADMAP](ROADMAP.md) | Next priorities and outstanding acceptance work |
| [ARCHITECTURE](ARCHITECTURE.md) | Package ownership, system boundaries and reading map |
| [Guided init](docs/init-onboarding.md) / [project model](docs/project-model.md) | Setup and recovery workflow / manifest and connection contract |
| `docs/providers/<provider>.md` | Implemented provider operations, defaults, credentials, generated files, provider-specific recovery, remaining features and pending verification |
| [Dependencies](docs/dependencies.md) | Reuse decisions, adopted libraries and concrete future adoption conditions |
| [Code standards](docs/code-standards.md) | File organization, constants, types, validation, options, scripts and fixtures |
| [Verification](docs/development-and-verification.md) / [terminal style](docs/terminal-style.md) | Acceptance criteria / presentation rules |
| AGENTS.md and skills | Contributor workflow; link to the technical contracts above |

Create a provider page with its first implemented operation and link from README and the integration guide. Update the owning document and affected references in the same change as behavior. Label proposals explicitly; do not portray a planned command or capability as implemented. Remove superseded instructions, tests and documents rather than keeping development history outside Git. When a new standing rule is established, update its authoritative home and remove conflicting guidance.

## Before finishing

- Perform a separate [simplification pass](.agents/skills/simplify-crake/SKILL.md): inspect every changed and new file, trace retained callers and retired behavior, check duplicated state and provider calls, verify the [code organization standards](docs/code-standards.md#review), and review the full diff. Reviews are read-only unless edits are requested.
- Test observable behavior and distinct failure, ownership and recovery outcomes. Keep stand-ins simple. Do not exhaustively test framework options or test providers' built-in permissions. Verify representative generated app and upstream interfaces where relevant. Follow [verification](docs/development-and-verification.md); mock results are not live-provider evidence.
- Run applicable tests, vet and builds and check documentation links. In the PR, link applicable decisions, state what changed, and distinguish verified behavior from remaining gaps. Use the [PR template](.github/pull_request_template.md). PR descriptions must include the current project structure, a distinct highlight of the main change, a base-branch comparison, and concrete function-call or connection examples. Link the [code walkthrough](docs/code-walkthrough.md) and update it when execution paths change.
