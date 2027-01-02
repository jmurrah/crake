# Init workflow

Owns the execution order of an authorized setup, confirmed resource identities, temporary recovery state and cloud cleanup. It receives a plan and authenticated runtime sessions from the [guided command](../../cli/commands/initapp/README.md), not terminal prompts.

## Start here

- [create.go](create.go): `State.Run(ctx, setup)` coordinates app creation, providers and final manifest publication.
- [state.go](state.go): `Paths`, `Reserve`, `New`, `Load` and receipt persistence.
- [database.go](database.go) and [hosting.go](hosting.go): provider-specific workflow steps using the adapters.
- [recovery.go](recovery.go) and [cleanup.go](cleanup.go): reconciliation, retry decisions, confirmed cloud cleanup and completion.

## Execution path

1. `State.Run` validates the setup and calls `prepareApp`. This calls `nextjs.Create(ctx, setup.Root, s.Name, s.Next, setup.Install)`. If Supabase is selected, it also uses `nextjs.InstallPackages` and `supabaseapp.WriteClient`.
2. `setupDatabase` creates the selected Supabase project using the adapter and calls `configureDatabase` to connect the app using its public settings.
3. `setupHosting` creates the Vercel project when selected; `deployHosting` calls `Session.SubmitProduction` and `Session.WaitProduction` when deployment is requested.
4. `connections.WriteNew(s.destination, s.Name, bindings)` publishes confirmed connection identities; `s.finish()` removes temporary setup bookkeeping.

Retry uses recorded identities and attempt evidence rather than blindly submitting another cloud operation. `State.Cleanup` only deletes confirmed cloud resources after authorization; local app code remains intact.

See [guided init and recovery](../../../docs/init-onboarding.md#retry-and-cleanup), [release and recovery](../../../docs/release-and-recovery.md), and [verification](../../../docs/development-and-verification.md). The [provider guides](../../integrations/README.md) identify adapter entry points.
