# CLI

Owns command contracts, dispatch, terminal interaction and exit status. Cloud operations and persistent workflow state belong to other packages.

## Start here

- [cli.go](cli.go): `Run` accepts arguments, root, terminal input and output streams. It dispatches to the command or tool handler and maps the outcome to an exit status.
- [help.go](help.go): public command help.
- [commands/initapp](commands/initapp/README.md): guided configuration and recovery interaction.
- [commands/connection/status.go](commands/connection/status.go): resolves the selected app and calls the [connection package](../connections/README.md).
- [tools.go](tools.go) and [install.go](install.go): managed tools, offline documentation and installation feedback.

The executable's [main.go](../../cmd/crake/main.go) creates the cancellable context and selects terminal input before calling `cli.Run`. Shared terminal rendering lives in [internal/terminal](internal/terminal); command usage errors live in [internal/command](internal/command). Neither owns provider operations.

See the [terminal style guide](../../docs/terminal-style.md) and [command reference](../../README.md) for observable behavior.
