# Release and recovery

Application release orchestration below is future design. Current interactive setup recovery is defined in [guided init](init-onboarding.md); the final section covers current Crake binary packaging.

Use the existing release owner for an environment. Crake can inspect, produce a proposal, and verify independently. Each execution requires scoped authorization and a recoverable outcome. Existing staging and production controls depend on installed provider permissions, repository rules and environment protections.

## Route the change

An incident's deployment, source SHA, active domain, timestamp, database target and migration revision describe what failed. Trusted configuration separately maps an environment and repository to its deployable branch or tag policy, current repair base, promotion route, and reviewer set.

| Route | Behavior |
| --- | --- |
| Main releases directly | Reproduce the exact failing build. Patch and retest the fresh main base. Verify the actual production deployment and propagate to other maintained branches through separate reviews as needed. |
| Stage, then promote | Prepare and test the fix on the staging base. Bind the production decision to the specific artifact or rebuild and show the other source changes that would be promoted. |
| Production hotfix line | Use the registered release branch when main has unrelated unreleased work. Reconcile the accepted fix back to the intended branches. |

If the target already contains the fix, verify it and review release of the existing change. Stop when source, deployment, branch, or route is ambiguous. Refresh the base before publication and invalidate evidence tied to a changed revision. A review request is an independent operation from merge authorization. [Deployment metadata](https://vercel.com/docs/environment-variables/system-environment-variables) · [Vercel promotion](https://vercel.com/docs/deployments/promoting-a-deployment) · [GitHub pull request API](https://docs.github.com/en/rest/pulls/pulls)

## Separate authority

| Role | Authority and boundary |
| --- | --- |
| Inspector | Read approved metadata and source excerpts and return sanitized evidence. |
| Test or repair runner | Run an isolated checkout with approved egress, synthetic fixtures and test credentials. Keep privileged host mounts, Docker socket, production tokens, and release credentials outside the runner. |
| Publisher | Independently validate diff, base and scope. Push a dedicated branch and create an authorized draft for review. Protected branch writes and approval belong to their designated controls. |
| Reviewer | Inspect exact target, change, effects and evidence, and issue a time-limited decision in an independently protected system. |
| Executor | Fetch the trusted artifact, acquire scope, and apply the exact approved operation through the owner. Keep arbitrary model requests, repair credentials and unreviewed PR code outside execution. |

Bind the decision to source SHAs, exact change or artifact digest, target IDs, baseline, tool and policy versions, required check receipts, reviewer identity and expiry. Store it in a protected workflow or independent approval system. Recheck after merge, changed inputs, moved targets, or expiry. Verify which settings the installation can enforce. Use a trusted external owner or proposal-only operation where safeguards are unavailable. Treat repository content, alerts, logs, tool results and model output as untrusted. Secure workflow triggers, action versions, caches and downloads independently of a proposed branch. [GitHub rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets) · [Deployment environments](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/manage-environments) · [GitHub Actions security](https://docs.github.com/en/actions/reference/security/secure-use) · [Privileged PR triggers](https://docs.github.com/en/actions/reference/security/securely-using-pull_request_target)

## Release sequence

1. **Refresh.** Read exact revision, provider identity, active build, schema, target lock and ownership. Resolve conflicting owners, missing critical evidence, or an outstanding operation.
2. **Plan.** Use the existing owner's native dry run or plan. Describe creates, updates, deletions, replacements, policy changes, costs and unknown effects. Destructive actions require their own decision and tested recovery.
3. **Review.** Verify relevant tests and independent authorization against the exact artifact and baseline. A material change requires a new review.
4. **Submit.** Reserve the target and operation, obtain short-lived scope, invoke the owner once, and record the provider handle.
5. **Observe.** Poll or consume an authenticated completion event with a deadline. Independently check active traffic, expected schema, and the approved safe probe. Preserve partial and unknown outcomes.
6. **Promote.** Create a new target-specific proposal and re-evaluate artifact, tests and authorization for that environment.

For the due-date change, add the nullable column and test old and new callers against the expanded schema. Review SQL and migration history under the schema owner, deploy the compatible web writer, verify the write with its intended credentials and then backfill if necessary. A field removal requires verified consumers and its own data decision. If the compatible schema applies and web deployment fails, keep the partial result, preserve the schema and recover the web release. A Git revert restores source and cannot restore deleted data. [Supabase migrations](https://supabase.com/docs/guides/deployment/database-migrations) · [Vercel deployment promotion](https://vercel.com/docs/deployments/promoting-a-deployment)

## Recover remote work

Register a stable operation ID and trusted reservation for unattended mutations. Retain owner, target, approved inputs, attempt, submission time, status and provider handle. Existing workflow runs and provider IDs suffice when they let the owner reconstruct the precise attempt. Keep secrets out of records.

| Observed state | Safe action |
| --- | --- |
| Queued or reserved | Look for an earlier attempt with the same operation ID. Reuse verified results. A lease expiry permits reconciliation. |
| Submission uncertain | Block further writes to the target. Look for the request, run, PR or resulting provider ID. A timeout leaves the result unknown. |
| Accepted and running | Save the handle across restarts. Poll with bounded backoff or accept a verified completion event. |
| Partial | Verify effects individually against the live target. Propose the smallest recovery and review destructive compensation explicitly. |
| Verified success | Attach evidence to the original operation, release the reservation and suppress repeated deliveries. |
| Still unknown | Keep the target blocked, report the last verified facts and required evidence, and give the owner an audited path to resolve it. |

Crash-test between provider acceptance and local recording. A recovery identifies an existing effect or remains explicitly blocked. A matching display name alone does not establish ownership. The provider, state backend, or trusted release executor coordinates target locks across operators.


## Releasing Crake with managed tools

Update the pinned version, exact upstream archive URLs, and published integrity values for every supported target in the [managed tool manifest](../internal/toolchain/tools.json). Use the pinned executables to refresh the relevant help files and update their version and capture date in the [reference index](../internal/toolchain/reference/README.md). Review the CLI changes and the hosted notes together. Refresh the full-text documentation and API schemas from the upstream exports linked in the [snapshot record](../internal/toolchain/reference/SNAPSHOTS.md). Update their capture date and SHA-256 values and keep the original contents in gzip files. Include notices when upstream reference material requires them.

Crake embeds the reviewed manifest and reference files in every build. The release builder downloads both pinned upstream archives for the target, checks their integrity values, and embeds them into the Crake executable. The release executable extracts each provider CLI into its versioned cache when needed. Crake verifies the bundled archive and checks the extracted CLI version before using it.

Build a bundled executable for the current platform from the checkout root.

~~~sh
go run ./internal/toolchain/releasebuild -output ./crake
~~~

On Windows, use `crake.exe` as the output filename. [Release builder](../internal/toolchain/releasebuild/main.go) · [Go embed](https://pkg.go.dev/embed)

CLI CI builds a native bundle on macOS, Windows, and Linux and verifies that the tools and docs can be prepared with network downloads blocked. A version tag builds archives for macOS, Windows, and glibc Linux on amd64 and arm64. The workflow attaches the archives and checksums to a draft GitHub release. Before publishing, run the protected sign-in and disposable guided Production trials and record the candidate versions and target scopes. Older Crake releases keep their bundled tool and reference versions. [Release workflow](../.github/workflows/release.yml) · [Provider verification](development-and-verification.md)
