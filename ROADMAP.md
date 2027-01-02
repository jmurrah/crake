# Crake implementation roadmap

See the [architecture](ARCHITECTURE.md) for design decisions and [milestone evidence](ARCHITECTURE.md#milestones-and-evidence) for acceptance criteria.

## Current checkout

The [README](README.md) describes available commands; [guided init](docs/init-onboarding.md) defines the current setup workflow. Provider pages track supported functionality and remaining additions: [Supabase](docs/providers/supabase.md) · [Vercel](docs/providers/vercel.md).

## Verification remaining

Complete the [guided init acceptance trial](docs/development-and-verification.md#guided-init-verification), including both provider-specific verification lists and native Windows keyboard interaction. Run the bundled release checks before publication.

## Next proposed changes

| Proposed change | Decision and review evidence |
| --- | --- |
| Use existing provider projects during init | Implement the existing-project capability described on each provider page. Preserve ownership and distinguish adopted resources from resources Crake creates. |
| Connect an existing project read-only | Decide the minimum project metadata and evidence needed to identify a repo, deployment, and database. Show proposed bindings and access gaps before saving. Use the due-date example to reproduce a schema mismatch from a second checkout. |
| Agent files for generated projects | Decide the supported format, defaults and catalog approval process before shipping optional skills. [Proposal](docs/agent-files.md) |
