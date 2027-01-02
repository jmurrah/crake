## Project overview

Describe what Crake currently does and how the main parts fit together. Include a compact package map or Mermaid diagram showing the CLI, workflows, scaffolding, provider integrations, connection state, and toolchain as relevant. Link to `ARCHITECTURE.md` and the code walkthrough. Mark planned capabilities as planned.

## Changes at a glance

**Highlight the most important change here in bold.** Explain the developer-visible effect and why it matters.

Compare the branch with the PR base. Summarize each substantive change, including removed behavior, changed defaults, and affected files. Use a before/after table when useful. Separate changes in this PR from existing functionality.

## Code walkthrough

Trace the changed behavior through actual functions. Include file links and exact function names. Explain inputs, return values, state changes, and which caller invokes each function.

For example, a guided init change may touch `cli.Run`, `initapp.Run`, and `(*initproject.State).Run`. Show the relevant calls and explain how the workflow reaches a provider adapter or writes a generated file. Include a second example when another path changes, such as connection status or recovery. Use short code excerpts or a sequence diagram where they clarify the flow.

Use the actual arguments and outcomes in the PR being described. For example, the current init path includes

```go
nextjs.Create(ctx, setup.Root, s.Name, s.Next, setup.Install)
connections.WriteNew(s.destination, s.Name, bindings)
```

Explain how the first call creates the local app and the second records the selected connection identities in `platform.yaml`. These calls are examples of the level of detail expected. Replace them with the calls relevant to the change.

For a connection-status change, trace `connections.Read(directory)` through `connections.Check(ctx, entries, offline, os.Getenv)` to the selected provider verifier. Explain which data stays local and which operation contacts the provider.

## Design decisions

Link the relevant sections of `ARCHITECTURE.md`, provider pages, and `docs/dependencies.md` when applicable. Explain ownership, credential scope, and recovery implications. Record the concrete reason for custom code if an existing library was considered.

## Structure review

Confirm the `docs/code-standards.md` were applied to new and changed files, including constants/types, shared validation and options, workflow scripts and external test fixtures. Explain any deliberate exception.

## Verification

List checks actually run and their results. Separate local tests, mocked provider responses, and live provider trials. State remaining gaps and any platform limitations.
