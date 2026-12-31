# Crake contributor guidance

[ARCHITECTURE.md](ARCHITECTURE.md) is the reading map for Crake’s Go CLI, hosted-first delivery, and topic-specific design notes. The [roadmap](ROADMAP.md) tracks delivery status and proposed changes. The [dependency register](docs/dependencies.md) records each tool’s adoption condition, ownership boundary, and verification.

## Implementation and review

Keep changes within the requested scope. Use [Idiomatic Go](.agents/skills/go/SKILL.md) for Go work and [Crake Go CLI](.agents/skills/crake-go-cli/SKILL.md) for CLI and scaffold behavior. Crake's specific rules take precedence over generic examples. Respect the Go version in `go.mod`.

- Start with a direct implementation. Introduce packages, interfaces, dependencies and configuration only for a current need.
- Use [Crake project structure](.agents/skills/crake-project-structure/SKILL.md) when adding or reorganizing commands, frameworks, app workflows, or integrations.
- Give behavior-defining literals descriptive names and put them in the constants file for their concern.
- Validate external input once. Eliminate redundant work before removing error checks. Return errors directly when they already explain the failure. Add context only when it helps the caller act.
- Before finishing each implementation or PR, run a separate [simplification pass](.agents/skills/simplify-crake/SKILL.md) on the change. Keep reviews read-only unless edits were requested.

## Standing project rules

- Pin managed provider CLI releases and their platform-specific integrity values in Crake. Bundle the pinned executables, full upstream documentation text, and published API schemas with each platform’s Crake download. Guided use of a release must prepare those executables locally without asking users to install provider tools. When an agent needs provider instructions, run `crake docs` and open the relevant files listed in its local index. Review pin and reference changes together in release PRs. [Managed tools and offline docs](README.md#managed-tools-and-offline-docs)

- Offer only provider operations and configuration defaults implemented and verified by Crake. Use the pinned local provider references when maintaining them. In guided init, let developers choose creation alone or Crake-managed app configuration. Default to the first Production deployment when configuring Vercel and show it in the final review. Keep provider tokens, passwords, keys, runtime settings, and sign-in identities out of generated `platform.yaml`. [Guided init](docs/init-onboarding.md)

- Keep command names and arguments provider-neutral. Resolve the project's selected connection and dispatch by supported capability. Keep provider credentials, API calls, and recovery details in the owning adapter. Document provider-specific setup as an example under the shared workflow.

- Research existing solutions before implementing reusable behavior. Check the checkout and its dependencies, the standard library, official upstream tools, and maintained packages. Use or wrap a proven fit. Build custom code only for a concrete gap and record why the alternatives fall short. Follow [research before implementation](.agents/skills/crake-project-structure/SKILL.md#research-before-implementation).
- Before implementing a feature, use the [reading map](ARCHITECTURE.md#read-by-change) to read the applicable topic notes and library entries. Explain the chosen interface, owner, authority, affected state, and required evidence for that feature. For a PR, include this context and links to the relevant sections in the description, and compare the implementation and verification with them during review. Update the notes in the same change when a decision changes. Treat proposals and alternatives as design context.
- Keep tests short and centered on observable behavior. Cover the main path and distinct failure or recovery cases. Add narrow tests for specific logic that workflow tests would miss. Reuse simple fixture setup and avoid duplicate assertions or production logic in tests. See [Crake Go CLI verification](.agents/skills/crake-go-cli/SKILL.md#verification).
- When the user establishes a standing project rule, record it here in the same change. Update any affected docs or skills that conflict with it.
- Follow the [terminal style guide](docs/terminal-style.md) for every user-facing CLI change. Use the shared [terminal renderer](internal/cli/internal/terminal/terminal.go), default foreground text, and color only on selection, progress, and semantic status indicators. Keep machine results plain on stdout and progress and errors on stderr.
- When providing copyable commands in replies, docs, or CLI messages, include one direct link to the original documentation for each command or related command block. Use Crake's own docs for Crake commands and upstream docs for external tools. Place the link beside the commands.
- For every external tool, detect the user's operating system and, when relevant, architecture, Linux distribution, available package managers, and shell before suggesting installation or updates. Link to the matching official instructions beside the command. If detection is uncertain or no supported installer is available, link to the official installation guide and explain the manual steps. Never guess a package manager or silently install tools. See [external tool guidance](.agents/skills/crake-go-cli/SKILL.md#external-tool-guidance).
- Apply the same output contract to every external install Crake runs. Show the tool and version when available, compact progress, and a completion result. Stream upstream install logs only in debug mode. See [external install output](.agents/skills/crake-go-cli/SKILL.md#external-install-output).
- Use the official upstream initializer for each supported framework. Let it own the starter files, dependency versions, lockfiles, and app ignore rules. Crake should add only files or changes required by an explicitly requested feature.
- Treat the upstream initializer's exit status as the result of app generation. Report initializer failures and return a nonzero exit code. Crake's default checks exercise its Go code and CLI contract. Generated app install and build checks belong to the generated app.
