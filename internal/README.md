# Code map

Start here to understand the implemented Go CLI. [Architecture](../ARCHITECTURE.md) owns system boundaries; [roadmap](../ROADMAP.md) owns future work.

## Current component diagram

This is the canonical Mermaid diagram for the repository and PRs. Arrows represent major calls or ownership relationships, not every import. Optional providers participate only when selected.

```mermaid
flowchart TD
    Main["cmd/crake · main"]
    CLI["internal/cli · dispatch"]
    Init["initapp · guided setup"]
    Status["connection · status command"]
    Workflow["initproject · setup and recovery"]
    Connections["connections · manifest and checks"]
    Scaffold["scaffold · app paths and files"]
    Next["nextjs · framework initializer"]
    AppSupabase["scaffold/providers/supabase · app bindings"]
    Supabase["integrations/supabase · provider API"]
    Vercel["integrations/vercel · provider CLI"]
    Tools["toolchain · managed tools and references"]

    Main --> CLI
    CLI --> Init
    CLI --> Status
    CLI --> Tools
    Init --> Workflow
    Init -->|account and target selection| Supabase
    Init -->|account and target selection| Vercel
    Workflow -->|write connections| Connections
    Workflow --> Scaffold
    Workflow --> Next
    Workflow --> AppSupabase
    Workflow --> Supabase
    Workflow --> Vercel
    Status -->|read and check| Connections
    Connections -->|live check| Supabase
    Connections -->|live check| Vercel
    Connections -->|safe file write| Scaffold
    Next --> Scaffold
    AppSupabase --> Scaffold
    AppSupabase --> Supabase
    Supabase --> Tools
    Vercel --> Tools
```

## Where to start

| Area | Responsibility | Entry point |
| --- | --- | --- |
| [Process](../cmd/crake/main.go) | Startup, cancellation and exit | `execute` |
| [CLI](cli/README.md) | Dispatch, prompts, output and command contracts | `cli.Run` |
| [Guided setup](cli/commands/initapp/README.md) | User choices and review | `initapp.Run` |
| [Init workflow](workflows/initproject/README.md) | Ordered side effects, receipts and cleanup | `State.Run` |
| [Connections](connections/README.md) | Manifest and read-only status | `Read`, `Check` |
| [Scaffolding](scaffold/README.md) | Local app creation and generated files | `nextjs.Create` |
| [Integrations](integrations/README.md) | Provider identity and requests | Provider clients and sessions |
| [Toolchain](toolchain/README.md) | Pinned CLIs and offline references | `Lookup`, `ExportDocs` |

For a package not listed here, start with its caller and the nearest package guide. See [code preferences](../.agents/skills/code-preferences/references/code-preferences.md) for file organization.

Update this diagram when components or major relationships change. Keep component IDs stable for PR comparisons. Do not include every function, test, file, or incidental import.
