# Connections

Owns the local connection manifest and read-only provider status coordination. It does not provision, deploy or repair resources.

## Start here

| File | Responsibility |
| --- | --- |
| [config.go](config.go) | `Read(directory)` parses `platform.yaml` into named connections; `WriteNew(directory, name, bindings)` publishes the manifest for completed setup. |
| [types.go](types.go) and [validation.go](validation.go) | Domain shapes and declaration validation. |
| [status.go](status.go) | `Check(ctx, entries, offline, getenv)` evaluates declarations and returns individual status results. |
| [verifiers.go](verifiers.go) | Provider-specific validation and live read checks. |

## How it connects

1. [connection.Run](../cli/commands/connection/status.go) resolves the application path, calls `Read` and filters the requested name.
2. `Check` validates each entry and selects the appropriate verifier. Offline checks stop at local configuration; live checks require the supported provider and credentials.
3. The Supabase verifier calls `ProjectStatus`; the Vercel verifier opens a session and calls `VerifyProject`. Provider outcomes map to connection results, which the CLI renders.
4. Separately, [initproject.State.Run](../workflows/initproject/create.go) calls `WriteNew` with confirmed provider identities after successful setup.

The [connection contract](../../docs/project-model.md#connections) owns manifest fields and status meanings. Provider authentication and requests belong to [integrations](../integrations/README.md). Tests use local fixtures to exercise Crake's status behavior, not the provider's internal permissions.
