---
name: simplify-crake
description: Review Crake changes for unnecessary work, error handling and abstractions after implementation and before each PR.
---

# Simplify the change

Run this as a separate pass after implementation. Use [deslop](../deslop/SKILL.md) in audit mode. Inspect the requested change, including new files. Apply supported cleanups when edits were requested; keep reviews read-only.

1. Identify the observable behavior required by the request, roadmap, callers and tests. Keep tests that catch distinct failures.
2. Trace one successful command and its failure paths. Look for values computed twice, commands built then replaced, redundant validation and fallbacks without a current caller. Remove the extra operation and its error path together.
3. Ask what each check protects. Keep prerequisite checks before writes, cancellation, atomic collision protection and ownership-aware cleanup. An early collision diagnostic and an exclusive directory creation serve different purposes.
4. Keep platform-specific details out of the main workflow when they obscure it. Remove pass-through wrappers and speculative layers. Never hide failures to shorten a function.
5. Check that changed code, tests, and state have the owner named in the [architecture map](../../../ARCHITECTURE.md#cli-and-workflow-boundaries). Keep recovery checks that protect recorded resources and uncertain remote outcomes.
6. Review the resulting diff. Run the applicable [Crake checks](../../../docs/development-and-verification.md) and report any unverified behavior.
