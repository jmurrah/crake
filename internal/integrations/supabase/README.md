# Supabase adapter

Owns Supabase Management API calls and provider authentication. Does not generate app files or coordinate multi-provider setup.

## Start here

- [supabase.go](supabase.go): `New` constructs the API client; shared request handling.
- [cli.go](cli.go): browser authentication and account session through the managed CLI.
- [provision.go](provision.go): organization, region and project operations, including `Client.Create`, `ProjectStatus` and `DeleteProject`.
- [readiness.go](readiness.go): project readiness and publishable key retrieval.

[initapp](../../cli/commands/initapp/README.md) selects an account and target. [initproject](../../workflows/initproject/README.md) provisions and records the resource, and [scaffold/providers/supabase](../../scaffold/providers/supabase) configures the local app using the ready project. [connections](../../connections/README.md) uses `ProjectStatus` for read-only checks.

See [Supabase support and remaining work](../../../docs/providers/supabase.md) for credentials, capabilities, defaults and pending live verification.
