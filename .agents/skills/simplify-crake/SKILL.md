---
name: simplify-crake
description: Review Crake changes for unnecessary work, error handling and abstractions after implementation and before each PR.
---

# Simplify the change

Use [deslop](../deslop/SKILL.md) in audit mode for this pass. Inspect the requested change, including new files. During implementation, apply supported cleanups to your own changes. For review alone, report findings.

1. Identify the observable behavior required by the request, roadmap, callers and tests. Keep tests that catch distinct failures.
2. Trace one successful command and its failure paths. Look for values computed twice, commands built then replaced, redundant validation and fallbacks without a current caller. Remove the extra operation and its error path together.
3. Ask what each check protects. Keep prerequisite checks before writes, cancellation, atomic collision protection and ownership-aware cleanup. An early collision diagnostic and an exclusive directory creation serve different purposes.
4. Keep platform-specific details out of the main workflow when they obscure it. Remove pass-through wrappers and speculative layers. Never hide failures to shorten a function.
5. Check ownership of new code, constants, and tests against the [Crake layout](../crake-go-cli/SKILL.md#project-layout). Look for behavior-defining literals hidden in control flow and move them to the owning constants file. Each new package should serve a current responsibility and have clear callers.
6. Review the resulting diff and rerun the applicable [Crake checks](../crake-go-cli/SKILL.md#verification). Report what changed, what was preserved and any unverified behavior.
