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

- Keep process startup, signal handling, and exit in `cmd/crake/main.go`. The executable calls `internal/cli`, which owns arguments, help, exit codes, and stream handling.
- Keep the scaffold workflow in `internal/scaffold`. It owns project names, destinations, and the Next.js initializer. It returns results and errors to its callers and has no dependency on the CLI.
- Give independently callable workflows and provider integrations named packages under `internal/` as they land. Keep dependencies directed from the entry point to the CLI to the workflow. Add packages around responsibilities that have a current caller.
- Put behavior-defining values in the owning package's constants file. Keep command names, flags, and exit codes in `internal/cli/cli_constants.go`. Keep scaffold limits, paths, permissions, executable names, and initializer selection in `internal/scaffold/scaffold_constants.go`.
- Keep protocol tokens together where they form a readable argument list. Keep self-explanatory syntax, one-off diagnostic text, and independent test expectations inline. Use named variables for values Go cannot express as constants, such as compiled regular expressions.
- Place tests alongside the code in `*_test.go` files named for the behavior they cover. Exercise the CLI contract through `cli.Run` and scaffold behavior through `scaffold.Create`. External `*_test` packages can exercise an importable package solely through its exported API.
- Keep checked-in fixtures in the owning package's `testdata/`. Create writable fixtures in `t.TempDir()`. Keep live provider checks separate from the credential-free default test run.

## CLI and scaffold behavior

- Treat arguments, flags, exit codes, and output as the CLI contract. Write results to stdout and progress and errors to stderr. Keep streams injectable where command tests need them.
- Validate inputs and prerequisites before writes. Preserve existing files on destination collisions. On failure or cancellation, clean up only files owned by the current attempt, or tell the user what was left and how to recover.
- Follow the upstream initializer rule in [AGENTS.md](../../../AGENTS.md#standing-project-rules). Leave starter contents and dependency installation to the initializer. Report a nonzero initializer exit as an init failure.

## Verification

- Start with the smallest test that can catch the behavior. Use Go's `testing` package, table-driven cases when they clarify related inputs, and `t.TempDir()` for filesystem tests. Ordinary tests should run without developer credentials or live provider calls.
- Exercise command-facing behavior through the command entry point when it matters, including exit status, separate output streams, and the files left behind. Use local stand-ins when testing how Crake handles upstream command failures. Crake CI builds and tests the Go CLI. Exercise platform-specific subprocess behavior on the target OS and report which platforms were tested.
- Format changed Go files with `gofmt`. For Go changes, run `go test ./...` and `go vet ./...` from the module root.

## References

- Readability and API boundaries. [Google Go Style](https://google.github.io/styleguide/go/) · [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) · [Go module layout](https://go.dev/doc/modules/layout)
- Error handling. [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md#errors) · [Go error wrapping](https://go.dev/blog/go1.13-errors)
- Test selection and package visibility. [Datadog Agent test approach](https://datadoghq.dev/datadog-agent/dev/test/category/) · [Go testing](https://pkg.go.dev/testing) · [Datadog Agent Go guidelines](https://datadoghq.dev/datadog-agent/guidelines/languages/go/)
- Command behavior and subprocess portability. [GitHub CLI command development](https://github.com/cli/cli/blob/trunk/docs/command-development.md) · [Go os/exec](https://pkg.go.dev/os/exec)
