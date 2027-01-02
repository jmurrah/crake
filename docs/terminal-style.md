# Terminal style guide

Crake's CLI should be quiet, clear, and recognizably consistent. Prefer the compact output of established developer tools over a dashboard-like interface. The terminal's own foreground, background, font, and accessibility settings remain authoritative.

This guide applies to interactive setup, help, provider authentication, installs, provisioning, connection status, deployment, and recovery. It defines the target presentation, not a claim that every current screen already follows it.

## Appearance

- Color section titles electric cyan and make them bold. Use the default terminal foreground for option labels, values, commands, and messages. Use blank lines for meaningful separation.
- Electric cyan is the accent for section titles, the selected dot, and the active spinner. Green means success, red means failure, and yellow means warning. Keep values and status messages in the default terminal foreground.
- Use the terminal's ANSI cyan (color 6), matching the Zsh robbyrussell prompt. The terminal palette controls its exact appearance. Respect `NO_COLOR` and avoid setting the background.
- Use bold default foreground for subsection and prompt titles, including Project name, Tech stack, Database, and Hosting. Keep selected dots cyan and unselected dots in the default foreground.
- Keep secondary details in normal text or a readable muted treatment. Never dim essential information.
- Indent related lines consistently by two spaces. Align short label/value rows, wrap long values to the available width, and leave one blank line between distinct sections. Use sentence case.
- No banners, large ASCII logos, decorative frames, unnecessary separators, or full-screen interface for ordinary commands. A one-line response needs no heading.

## Indicators

| Meaning | Interactive marker | Plain/ASCII fallback |
| --- | --- | --- |
| Selected | `●` (electric cyan) | `>` or numbered selection |
| Unselected | `○` (default foreground) | Unselected numbered option |
| Running | Single inline spinner (electric cyan) | Verb in progress, e.g. `Installing...` |
| Successful or verified | `✓` (green) | `OK:` |
| Failed | `✗` (red) | `Error:` |
| Warning | `!` (yellow) | `Warning:` |
| Neutral/pending/skipped | `·` (default foreground) | Text label |

The message must convey the result even if the marker or its color is unavailable. Only claim completion once the corresponding operation has succeeded. Distinguish created, configured, deployed, verified, skipped, and unknown outcomes.

## Interaction

Ask only for choices needed by the current workflow. Show the question, relevant options, and short descriptions when they resolve ambiguity. Keep circles and labels in fixed columns as selection moves. Use arrow keys and Enter for selection. Show Shift+Tab back in the navigation footer from every setting after the first and from review. Replace the current prompt when going back, removing its old text and any review summary before showing the previous setting. Add a blank line before the footer. Default the final confirmation to Create. Keep review rows concise and omit redundant explanations. Give the focused confirmation button a cyan background with readable text. Use a bracketed label when color is disabled. Make cancellation clear. Retain Crake's existing accessible numbered-prompt mode. Validate input inline and explain how to correct it. Mask secret inputs and never echo credentials.

Before consequential changes, review the actual local path, provider account or organization, resources to create or change, and deployment destination. Surface costs or destructive effects when relevant. Do not change the existing approval or recovery contract merely to improve presentation.

Illustrative selection:

```text
Database
  ○ None
  ● Supabase

  ↑ ↓ Select · Enter Confirm
```

## Progress and results

Show a compact, persistent record of meaningful completed operations, not every subprocess event. Use one inline spinner for an active operation and replace it with the final result. Show real progress when measurable; never invent percentages or timing. At project creation, display every selected stage immediately in execution order. Keep waiting stages marked with a static dot. Animate only the active stage and replace its spinner with a success or failure marker when it finishes. Keep deployment verification inside the deployment stage. Avoid terminal capability queries during short-lived progress displays. Include resolved tool versions for installation and updated versions if verified.

When waiting on a remote service, name the operation and target. Keep routine upstream installation output hidden during normal guided setup; expose it through the existing debug mode, without animations. If a step fails, report the problem once, preserve the exit status, and give the appropriate recovery action and documentation. A partial run must identify recorded resources and distinguish confirmed changes from uncertain results.

Illustrative completed and active lines (not a literal run):

```text
Create project

  ✓ Created Next.js application
  ✓ Configured Supabase
  ⠋ Deploying to Vercel Production
```

After success, leave a blank line before links to the local app, created provider projects, and the verified live URL when available. Omit redundant configuration status labels and project ID lines. Include a direct documentation link beside any recommended command. Never report a live URL as verified until the corresponding workflow check passes.

## Output contract and compatibility

- Keep machine-readable results on stdout and diagnostics, instructions, and progress on stderr. Do not inject decoration into paths, IDs, URLs, or machine output. Preserve existing command arguments, formats, exit codes, and cancellation semantics.
- Use animation only when the progress stream is interactive and the environment supports it. In CI, pipes, and redirected output, emit ordinary readable status lines. Do not print cursor-control sequences there.
- Respect a nonempty `NO_COLOR`, `TERM=dumb`, and Crake's existing `CRAKE_PLAIN_PROMPTS=1` mode. Provide readable ASCII or numbered alternatives when Unicode is unsupported or accessible prompts are requested.
- Keep help short: purpose, usage, available commands or options, and documentation. Use the same visual hierarchy across all commands.
- Preserve neutral output when debugging and never expose tokens, passwords, keys, or sensitive provider responses.

## Implementation and review

Use the existing [shared terminal renderer](../internal/cli/internal/terminal/terminal.go), Huh forms, Bubbles spinner frames, Bubble Tea and Lip Gloss styling. Keep the styling decisions shared at the CLI boundary; workflows and provider adapters should not encode terminal colors or cursor behavior. Do not introduce another runtime dependency, separate rendering framework, or extension point just for visual consistency.

For terminal changes, exercise normal success, actionable failure, cancellation, and the relevant plain/redirected/debug modes. Verify selected dots and progress markers in both light and dark terminals, with `NO_COLOR`, in narrow widths, and on supported macOS and Windows terminals when available. Confirm that output streams, exit codes, resource IDs, and recovery behavior remain intact. Report any platform or live-provider trial not performed.

## Public references

- [Command Line Interface Guidelines](https://clig.dev/#output): concise human-readable output, scriptability, errors, and interactivity.
- [GitHub CLI design foundations](https://github.com/cli/cli/blob/trunk/docs/primer/foundations/README.md): typography, spacing, restrained color, symbols, and terminal customization.
- [PatternFly CLI handbook](https://www.patternfly.org/content-design/writing-guides/cli-handbook/): usable command structure, accessibility, and clear feedback.
- [NO_COLOR convention](https://no-color.org/): opt out of ANSI color.
- [Cloudflare C3 onboarding](https://blog.cloudflare.com/blazing-fast-development-with-full-stack-frameworks-and-cloudflare/), [shadcn CLI](https://ui.shadcn.com/docs/cli), and [uv](https://github.com/astral-sh/uv): visual references for guided setup, concise operation results, and installation output.
- [Huh](https://github.com/charmbracelet/huh) and [Lip Gloss](https://github.com/charmbracelet/lipgloss): existing implementation primitives.
