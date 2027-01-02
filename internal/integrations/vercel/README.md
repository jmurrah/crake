# Vercel adapter

Owns Vercel identity, team and project operations and production deployment through the managed Vercel CLI. The caller authorizes deployment and cleanup.

## Start here

- [session.go](session.go): `OpenSession`, sign-in, account and team selection.
- [api.go](api.go) and [deploy.go](deploy.go): CLI/API execution and response handling.
- [projects.go](projects.go): `CreateProject`, `VerifyProject` and `DeleteProject`.
- [production.go](production.go): `SubmitProduction`, `WaitProduction` and uncertain-attempt reconciliation.

[initapp](../../cli/commands/initapp/README.md) selects hosting identity. The [init workflow](../../workflows/initproject/README.md) passes the confirmed target to the session, associates deployment attempts with the setup receipt, and decides whether to retry. [connections](../../connections/README.md) calls `VerifyProject` for read-only status. [Toolchain](../../toolchain/README.md) resolves the pinned CLI.

See [Vercel support and remaining work](../../../docs/providers/vercel.md) for the provider contract and pending live verification.
