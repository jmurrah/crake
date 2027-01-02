# Provider integrations

Owns provider identity, authentication, request execution, response handling and error classification. Each provider has an independent adapter; shared provider concerns belong here only when used across adapters.

| Adapter | Start here |
| --- | --- |
| [Supabase](supabase/README.md) | Management API client and browser sign-in |
| [Vercel](vercel/README.md) | CLI-backed sessions, project operations and deployment |

The [init workflow](../workflows/initproject/README.md) composes write operations; the [connections package](../connections/README.md) uses read operations for status. Generated client source and public app configuration belong to [scaffolding](../scaffold/README.md). Bundled executable resolution belongs to [toolchain](../toolchain/README.md).

See [integration scope](../../docs/integrations.md). Supported and outstanding provider functionality is maintained in the [provider pages](../../docs/providers), not repeated in adapter guides.
