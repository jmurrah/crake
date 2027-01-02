# Scaffolding

Owns local app destinations, safe file publication, upstream framework initialization and generated provider bindings. The workflow owns when each step runs.

## Start here

- [destination.go](destination.go): `Destination` resolves the app directory.
- [files.go](files.go): `RequireNodeApp` and `WriteStarterFile` validate app requirements and publish local files.
- [frameworks/nextjs](frameworks/nextjs/README.md): creates the app using the official framework initializer.
- [providers/supabase](providers/supabase): `WriteClient` generates the client helper; `ConnectApp` prepares public settings; `ReadPublicConfig` reads them for later use.

The [init workflow](../workflows/initproject/README.md) calls the framework and provider-specific scaffold functions. Provider API calls remain in [integrations](../integrations/README.md). The connection manifest is owned by [connections](../connections/README.md), which uses safe scaffold file operations.

See [guided init](../../docs/init-onboarding.md) and [Supabase support](../../docs/providers/supabase.md) for generated file contracts.
