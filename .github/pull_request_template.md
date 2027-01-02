## Project overview

<!--
Briefly describe Crake's current implemented scope. Link [architecture decisions](../ARCHITECTURE.md) and the [code map](../internal/README.md). Mark future capabilities as planned. Use links to the relevant branch or commit when publishing the PR, including file and line links for examples.

Copy the current Mermaid block from `internal/README.md#current-component-diagram` into this PR in a `mermaid` fence. Preserve its component IDs and relationships; use the actual diff against the PR base, including new and removed files, to annotate the affected components. Compare with the merge base (for example, `git diff --name-status <base>...HEAD`). Map changed implementation files to their most specific owning component; changing files inside an existing component marks it modified, not added or removed. The canonical diagram stays neutral and is updated in the same change only when architecture changes.

- **Added (green):** new component.
- **Modified (amber):** existing component whose implementation or major relationships changed.
- **Removed (red):** component present at the base and removed in this PR. Restore its base node and relevant previous connections in the PR copy, not the canonical map.
- **Unchanged:** default Mermaid style, retained for context. Do not mark a component modified merely because it is a caller or dependency of changed code.

Prefix affected node labels with their status so the distinction does not rely on color. Label added or removed major relationships in the PR copy; use dashed edges for removed relationships. Use these classes in the PR copy only:

```mermaid
flowchart LR
    Existing["Unchanged component"]
    New["ADDED · new component"]:::added
    Changed["MODIFIED · existing component"]:::modified
    Retired["REMOVED · old component"]:::removed
    Existing --> Changed
    Changed -->|added| New
    Changed -.->|removed| Retired
    classDef added fill:#d1fae5,stroke:#047857,color:#064e3b,stroke-width:2px
    classDef modified fill:#fef3c7,stroke:#b45309,color:#78350f,stroke-width:2px
    classDef removed fill:#fee2e2,stroke:#b91c1c,color:#7f1d1d,stroke-width:2px,stroke-dasharray:5 3
```

Replace this legend example with the annotated canonical graph. For documentation-only or other non-component changes, link the canonical diagram and state that no code component changed; include a diagram only if it clarifies an altered architecture decision.
-->

## Changes at a glance

<!--
**Highlight the most important change here in bold.** Explain the developer-visible effect and why it matters.

Compare with the PR base. Summarize substantive changes, removed behavior, changed defaults and affected files. Separate existing functionality from this PR's changes; use a before/after table when useful.
-->

## Changed execution paths

<!--
Trace changed behavior through actual function calls with repository file links and exact function names. Explain inputs, outcomes, state changes and caller relationships. Include separate examples when independent flows change.

For example, an init change may pass through `cli.Run`, `initapp.Run` and `(*initproject.State).Run`, then call:

```go
nextjs.Create(ctx, setup.Root, s.Name, s.Next, setup.Install)
connections.WriteNew(s.destination, s.Name, bindings)
```

Explain local app creation and publication of selected connection identities in `platform.yaml`. A status change may instead trace `connections.Read(directory)` through `connections.Check(ctx, entries, offline, os.Getenv)` to the selected verifier, distinguishing local data from provider calls.

Replace examples with calls relevant to this PR. Keep code excerpts short. Link the related package guides instead of rewriting the full implementation walkthrough.
-->

## Design and review

<!--
Link the relevant architecture decisions, provider pages and dependency register. Explain ownership, credential scope, recovery implications and reasons for custom code when relevant.

Confirm the [code preferences](../.agents/skills/code-preferences/references/code-preferences.md) were applied, including constants, types, shared validation and options, workflow scripts and external test fixtures. Review the full diff using [Google's code review guide](https://google.github.io/eng-practices/review/reviewer/looking-for.html) and the [simplification pass](../.agents/skills/simplify-crake/SKILL.md). Explain deliberate exceptions. Update the canonical component map and affected package guides only when their scope changes.
-->

## Verification

<!--
List checks actually run and results. Distinguish local tests, mocked provider responses and live provider trials. State remaining gaps and platform limitations.
-->
