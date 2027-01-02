# Code walkthrough

Start with the [architecture map](../ARCHITECTURE.md) for package ownership. This page follows the implemented commands through their callers. The [roadmap](../ROADMAP.md) lists future work.

## Where to look

| Code | Responsibility | Start here |
| --- | --- | --- |
| [cmd/crake](../cmd/crake) | Process startup and interrupt cancellation | `execute` |
| [internal/cli](../internal/cli) | Command dispatch, help, exit codes | `cli.Run` |
| [initapp](../internal/cli/commands/initapp) | Prompts, plan review, progress, retry choices | `guided`, `wizard.plan`, `wizard.run` |
| [initproject](../internal/workflows/initproject) | Ordered setup, recovery record, cloud cleanup | `State.Run`, `State.Cleanup` |
| [scaffold](../internal/scaffold) | App paths, file publication, framework and provider files | `nextjs.Create`, `supabase.WriteClient` |
| [integrations](../internal/integrations) | Provider authentication, API requests and deployment | `Client.Create`, `Session.SubmitProduction` |
| [connections](../internal/connections) | Read manifest and verify declared targets | `Read`, `Check` |
| [toolchain](../internal/toolchain) | Resolve pinned CLIs and export bundled references | `Lookup`, `ExportDocs` |

Within any package, start with `constants.go` for values and `types.go` for data shapes when present. Follow [code standards](code-standards.md) for the complete file layout.

## Guided initialization

```mermaid
flowchart TD
    A["cmd/crake execute"] --> B["cli.Run"]
    B --> C["initapp.Run"]
    C --> D["wizard.plan and review"]
    D --> E["State.Run"]
    E --> F["Scaffold and provider adapters"]
```

1. `execute` passes arguments, terminal streams and a cancellable context to `cli.Run`. The dispatcher selects `initapp.Run` for `init`.
2. `guided` calls `wizard.prepare`. The plan (`plan.go`) collects Next.js choices from `options.go`, binds them to the current configuration and selected provider targets, checks name conflicts through `validation.go` and presents the review. `forms.go` and `settings.go` own interaction; `terminal.ColorEnabled` determines shared color availability. A matching unfinished setup can be loaded.
3. `State.Run` calls `prepareApp`. That calls `nextjs.Create(ctx, setup.Root, s.Name, s.Next, setup.Install)`. Next.js initialization runs the official tool and adds the app's `AGENTS.md`.
4. For Supabase, `nextjs.InstallPackages` installs the SDK and `supabase.WriteClient` writes the helper. `setupDatabase` calls the Management API client to create the project, then `configureDatabase` calls `supabase.ConnectApp` to wait for readiness and write public settings.
5. For Vercel, `setupHosting` creates the project using the selected team and Supabase public settings when applicable. `deployHosting` calls `Session.SubmitProduction` and `Session.WaitProduction` when deployment is requested.
6. `connections.WriteNew` writes `platform.yaml` with the selected provider and project identities. `State.finish` removes temporary recovery bookkeeping.

The workflow records confirmed cloud IDs and pending attempts. An uncertain create or deployment requires reconciliation before another write. Cleanup verifies recorded targets and leaves local application code intact. See [guided init](init-onboarding.md) for the recovery contract.

## Connection checks

```mermaid
flowchart TD
    A["cli.Run"] --> B["connection.Run"]
    B --> C["connections.Read"]
    B --> D["connections.Check"]
    D --> E["Provider read verifier"]
```

`connection.Run` resolves the app directory and calls `connections.Read(directory)` for named entries from `platform.yaml`. It filters the requested name and calls `connections.Check(ctx, entries, offline, os.Getenv)`. Live checks dispatch to the matching provider verifier in `connections/verifiers.go`. Supabase uses `ProjectStatus` with a token. Vercel opens a session and calls `VerifyProject`. Offline checks read local declarations only. The command prints results and returns an error when a connection needs attention.

## Managed tools and references

`cli.Run` dispatches `tools setup` to `setupTools`, which selects each pinned tool with `toolchain.Select` and calls `Tool.Install`. Provider adapters use `toolchain.Lookup` to resolve the executable. The `docs` command calls `toolchain.ExportDocs` and prints the local reference directory. Release builds bundle provider archives. Source builds may require explicit tool setup. `ci.yml` calls `scripts/ci/verify-bundle.sh`; `release.yml` calls `scripts/release/build-bundle.sh` and `scripts/release/create-draft.sh`. The Go release builder remains the owner of provider archive downloads and executable embedding.

## Verification boundaries

Go tests cover CLI contracts and workflow behavior with local provider stand-ins. They cannot establish live authentication, provider provisioning or deployment success. See [verification](development-and-verification.md) and the [Supabase](providers/supabase.md) and [Vercel](providers/vercel.md) pages for outstanding trials.
