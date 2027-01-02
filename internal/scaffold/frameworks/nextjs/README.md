# Next.js scaffolding

Owns the bridge between Crake's framework choices and the official Next.js initializer. Upstream owns starter source, dependencies, lockfiles and app ignore rules.

## Start here

- [create.go](create.go): `Create` is called by the init workflow with root, name, configuration and install-output handling. It runs the initializer and writes Crake's app guidance.
- [config.go](config.go) and [options.go](options.go): configuration arguments and defaults.
- [validation.go](validation.go): supported configuration validation.
- [initializer.go](initializer.go): resolves and runs the initializer and exposes `InstallPackages` for selected features.

The [guided command](../../../cli/commands/initapp/README.md) collects choices; the [workflow](../../../workflows/initproject/README.md) coordinates app creation and optional SDK installation. App-specific provider files belong to the provider scaffold package. Templates and initializer test fixtures stay alongside their owner.

See [guided init](../../../../docs/init-onboarding.md) for supported choices and the initializer contract.
