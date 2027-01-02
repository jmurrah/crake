# Agent files for generated projects

## Status and goal

This is a future-work proposal. No optional skills, catalog entries, or installation workflow have been selected or implemented. Crake already writes its own `AGENTS.md` during Next.js initialization. Keep that behavior as the baseline.

Crake should eventually let the maintainer hand-pick reusable coding-agent files and make them available to new projects. Developers should be able to start with useful guidance without searching for skills during each setup.

## Proposed experience

Keep the generated root `AGENTS.md` concise and specific to the project. It should describe the stack, repository layout, verification commands, and constraints Crake actually sets up. Put task-specific workflows in separate skills so agents can load them when needed.

The maintainer approves the catalog contents before they ship. During initialization, Crake could install a small default set and offer optional additions. Stack-based recommendations can follow once there are enough approved entries to make them useful. Whether any skills should be installed by default remains open. The initial catalog can be empty until the maintainer chooses its contents.

## Proposed file layout

Generated projects would keep instructions and skills in the repository so developers can review and edit them.

```text
my-project/
├── AGENTS.md
└── .agents/
    └── skills/
        └── <skill-name>/
            ├── SKILL.md
            └── references/  (only when needed)
```

The example describes the intended layout, not an approved skill. Preserve supporting files a selected skill needs. Verify the target coding agent’s discovery rules before shipping a format. Additional agent-specific formats can be considered separately.

For Crake, a versioned set of files and a small catalog are sufficient to explore first. Each entry should identify its name, description, compatible stacks, source, license, and pinned version or revision when applicable. Record local modifications to upstream material. Decide how to package the files with the Crake binary before implementation so initialization can work without fetching unreviewed content.

## Ownership and safety

Crake owns the initial copies it writes. The project owner controls them after creation. Preserve existing files on collision and report what could not be installed. Do not run scripts or install dependencies merely because a skill contains them. Review external content and its license before adding it to the catalog.

If updates are added later, record the installed catalog revision and enough information to detect local edits. Show changes before replacing files and require an explicit choice for conflicts. Keep the existing generated `AGENTS.md` separate from optional skill copies so the two do not overwrite each other.

## Suggested delivery order

1. Decide the supported agent format, whether any files are installed by default, and how the maintainer approves catalog entries.
2. Once files are approved, add a small catalog and copy selected files into newly generated projects. Use the existing scaffold file operations where they fit.
3. Add an optional selection step only if developers need to choose among entries. Keep initialization usable with no optional skills and avoid prompting for a single fixed default.
4. Consider stack recommendations, installation into existing projects, and update detection after the initial workflow is proven.

The initial implementation should verify that the existing `AGENTS.md` is still generated, selected skill files and their required resources are copied, unselected files are absent, and collisions preserve existing content. Test the empty catalog path as well. Verify the chosen agent can discover a sample skill before claiming compatibility.
