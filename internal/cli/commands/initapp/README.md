# Guided init command

Owns user interaction and builds the authorized plan for the [init workflow](../../../workflows/initproject/README.md). It does not own the cloud resource lifecycle.

## Start here

- [init.go](init.go): `Run` validates command arguments and enters guided setup.
- [wizard.go](wizard.go): `guided` calls `wizard.prepare` to select or load a plan.
- [plan.go](plan.go): `wizard.plan` assembles the framework, application and provider choices; [options.go](options.go) defines static choices.
- [accounts.go](accounts.go) and [validation.go](validation.go): account sessions, target selection and name checks.
- [review.go](review.go) and [recovery.go](recovery.go): final review and `wizard.run`, which executes the workflow and presents authorized retry or cleanup choices.

Forms, settings, progress and cursor handling support the interaction using the shared CLI renderer. Keep those presentation concerns here, separate from side effects.

A typical run reaches `wizard.prepare`, collects validated answers into an `initproject.Plan` and a runtime `Setup`, then calls `wizard.run`, which invokes `State.Run`. Provider sessions are passed to the workflow rather than persisted as credentials.

See [guided init](../../../../docs/init-onboarding.md) for the supported interaction, authorization and recovery contract.
