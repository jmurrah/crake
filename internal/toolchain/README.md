# Managed toolchain

Owns provider tool pins, bundled archive extraction, executable lookup and bundled offline documentation. It does not control when provider operations run.

## Start here

- [tools.json](tools.json): pinned tool metadata.
- [toolchain.go](toolchain.go): `Select`, `Lookup` and executable resolution.
- [install.go](install.go): `Tool.Install` prepares and verifies a managed tool.
- [docs.go](docs.go): `ExportDocs` publishes the embedded [reference bundle](reference/README.md).
- [bundle.go](bundle.go) and [releasebuild](releasebuild): release archive downloads and executable embedding.

The [CLI](../cli/README.md) calls `Select` and `Install` for explicit tool setup, and `ExportDocs` for `crake docs`. [Provider adapters](../integrations/README.md) use `Lookup` to resolve their executables. CI and release workflows call the checked-in [CI scripts](../../scripts/ci) and [release scripts](../../scripts/release); the Go release builder owns provider archive packaging.

See [release packaging](../../docs/release-and-recovery.md#releasing-crake-with-managed-tools) and [managed tools](../../README.md#managed-tools-and-offline-docs) for the release and source-build contracts.
