---
name: crake-go-cli
description: Implement or review Go code for Crake's CLI, including command behavior, Next.js scaffolding, subprocesses, and provider integration. Use when changing Go code, command contracts, generated app files, or their tests.
---

# Crake Go CLI

## Go implementation

- Prefer ordinary Go and the standard library. Keep command parsing and process exit handling at the CLI boundary. Give the workflow a callable Go entry point that returns errors. Keep related code in one package until a distinct responsibility needs its own package. Add a dependency or interface when the current change has a concrete use for it.
- Handle errors where the code can recover. Otherwise propagate them and report once at the CLI boundary. Return a descriptive error unchanged. For example, a filesystem error often includes both operation and path. Use `%w` when callers need the cause and `errors.Is` or `errors.As` to inspect it. Keep credentials out of errors and subprocess diagnostics.
- Pass `context.Context` through cancellable work. Use `filepath` for local paths and structured arguments with `os/exec` for subprocesses. Keep user input out of shell command strings. If the tool uses a Windows command shim, verify argument handling and paths with spaces on Windows.

## Project layout

- For package ownership and dependencies, use [Crake project structure](../crake-project-structure/SKILL.md).
- Put behavior-defining values in the owning package's constants file. Keep command names, flags, and exit codes in `internal/cli/cli_constants.go`. Keep shared scaffold limits, paths, and permissions in `internal/scaffold/scaffold_constants.go`. Store executable names and initializer selection in the framework package's constants file.
- Keep protocol tokens together where they form a readable argument list. Keep self-explanatory syntax, one-off diagnostic text, and independent test expectations inline. Use named variables for values Go cannot express as constants, such as compiled regular expressions.
- Place tests alongside the code in `*_test.go` files named for the behavior they cover. Exercise the CLI contract through `cli.Run`, Next.js app creation through `nextjs.Create`, and provider workflows through their exported entry points. External `*_test` packages can exercise an importable package solely through its exported API.
- Keep checked-in fixtures in the owning package's `testdata/`. Create writable fixtures in `t.TempDir()`. Keep live provider checks separate from the credential-free default test run.

## CLI and scaffold behavior

- Follow the [terminal style guide](../../../docs/terminal-style.md) and use the shared [terminal renderer](../../../internal/cli/internal/terminal/terminal.go) for help, errors, prompts, progress, and human-facing status.
- Follow [guided init](../../../docs/init-onboarding.md) for supported settings, provider selection, back navigation, and final review. Offer only implemented integrations. Crake writes the generated app’s `AGENTS.md` and disables upstream agent feedback.
- Treat arguments, flags, exit codes, and output as the CLI contract. Write results to stdout and progress and errors to stderr. Keep streams injectable where command tests need them.
- Validate inputs and prerequisites before writes. Preserve existing files on destination collisions. On failure or cancellation, preserve local app code and settings. Delete only confirmed, recorded cloud resources after authorization and Crake's own temporary bookkeeping; otherwise explain what remains and how to recover. See [guided init cleanup](../../../docs/init-onboarding.md#retry-and-cleanup).
- Follow the upstream initializer rule in [AGENTS.md](../../../AGENTS.md#standing-project-rules). Leave starter contents and dependency installation to the initializer. Report a nonzero initializer exit as an init failure.

## External install output

Use the same output contract for framework initializers, package managers, and any other external installer Crake invokes.

- In an interactive terminal, show the tool and resolved version when available, inline progress, and a check only after success. Report the installed version when it can be verified.
- For redirected streams and CI, use plain status lines on stderr. Respect `NO_COLOR` and keep results on stdout. Show a short actionable failure and preserve the nonzero exit status or cancellation.
- Expose upstream installer stdout and stderr in `--debug` mode, without animation so logs stay readable. Keep installer version resolution and subprocess handling in the owning package. Keep terminal rendering at the CLI boundary.
- Reuse the selected terminal renderer for new commands. See [terminal UI and Go compatibility](../../../docs/dependencies.md#terminal-ui-and-go-compatibility).

## External tool guidance

- Apply this guidance to every external tool, including framework initializers, provider CLIs, and package managers.
- Before suggesting an install or update, check the operating system and any relevant architecture, Linux distribution, available package managers, and shell. Use executable discovery and operating system information where needed. Avoid assuming a shell alias is available to subprocesses.
- Suggest a supported command only when its prerequisites are present. Place a direct link to the upstream instructions for that method beside the command.
- When detection is uncertain or no supported installer is available, link to the official installation or release page and describe the manual steps. Do not guess a package manager or invent commands.
- Do not download or install tools during a prerequisite check. Run installers only through an authorized workflow and follow the output contract above.

## Verification

- Start with one readable test of the main behavior through its normal entry point. Assert outcomes a caller can observe, such as exit status, written files, returned IDs, or whether a retry submitted a second request.
- Cover a failure or recovery case when it protects a distinct outcome. Add a focused unit test for edge cases only when the logic matters independently and existing tests would miss the regression.
- Keep setup close to the assertions. Reuse a small fixture helper when it removes real duplication. Use a table when inputs share the same setup and assertions. Give independent behaviors separate names so a failure says what broke.
- Keep provider stand-ins as small as the exercised contract. Use fixed inputs and expected outcomes. Avoid reimplementing the production path in the fixture or checking the same outcome at several test layers.
- Exercise command-facing behavior through the command entry point when it matters, including exit status, separate output streams, and the files left behind. Use local stand-ins when testing how Crake handles upstream command failures. Crake CI builds and tests the Go CLI. Exercise platform-specific subprocess behavior on the target OS and report which platforms were tested.
- Format changed Go files with `gofmt`. For Go changes, run `go test ./...` and `go vet ./...` from the module root.

## References

- Readability and API boundaries. [Google Go Style](https://google.github.io/styleguide/go/) · [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [Go module layout](https://go.dev/doc/modules/layout)
- Error handling. [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md#errors) · [Go error wrapping](https://go.dev/blog/go1.13-errors)
- Test selection and package visibility. [Datadog Agent test approach](https://datadoghq.dev/datadog-agent/dev/test/category/) · [Go testing](https://pkg.go.dev/testing) · [Datadog Agent Go guidelines](https://datadoghq.dev/datadog-agent/guidelines/languages/go/)
- Command behavior and subprocess portability. [GitHub CLI command development](https://github.com/cli/cli/blob/trunk/docs/command-development.md) · [Go os/exec](https://pkg.go.dev/os/exec)
