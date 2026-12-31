# Crake implementation roadmap

See the [architecture](ARCHITECTURE.md) for design decisions and [milestone evidence](ARCHITECTURE.md#milestones-and-evidence) for acceptance criteria.

## Current checkout

Guided init collects local choices, connects to the selected providers, discovers cloud targets, and reviews them before creating a Next.js app and optional new Supabase and Vercel projects. Each new project can be configured during init or recorded for manual setup. Vercel configuration defaults to a verified first Production deployment. Release builds bundle the pinned provider CLIs, which prepare from the download as needed. Init supports retry, saved progress and confirmed cleanup. See the [implemented sequence and verification record](docs/init-onboarding.md). The separate Preview command verifies its recorded deployment on resume.

## Verification remaining

| Milestone | Evidence |
| --- | --- |
| Guided init | Run the [live guided trial](docs/development-and-verification.md#guided-init-verification) with disposable provider targets, exercise browser sign-in and cleanup, and verify keyboard interaction on Windows. |
| Hosted Supabase | Local tests exercise conflict detection, ref verification, and migration recovery with provider doubles. The actual Next.js route returned success and failure against a local Data API stand-in. Run against a newly created disposable Supabase project, interrupt and resume with the same ref, and record its cleanup. |
| Vercel Preview | Local tests cover a missing Production baseline, unconfirmed submission, wrong deployment target, and resume with the same IDs. Run with a disposable Vercel project and confirm the actual Preview URL returns the database fixture. Verify recovery across an interruption. |

## Next proposed changes

| Proposed change | Decision and review evidence |
| --- | --- |
| Use existing provider projects during init | Discover resources under the selected owner, show their current configuration, and review any proposed overrides before writing. Preserve ownership and distinguish adopted resources from resources Crake creates. |
| Connect an existing project read-only | Decide the minimum project metadata and evidence needed to identify a repo, deployment, and database. Show proposed bindings and access gaps before saving. Use the due-date example to reproduce a schema mismatch from a second checkout. |

