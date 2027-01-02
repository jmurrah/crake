---
name: project-structure
description: Organize or review a project's packages, modules, files and dependency boundaries when designing or refactoring its structure.
---

# Project structure

- Read the repository instructions and trace entry points, callers, data ownership and side effects before moving code.
- Keep related behavior together. Split files by responsibility within the existing module first.
- Give each module a clear owner and a small public interface. Add packages when a distinct responsibility and current caller justify them.
- Keep presentation, business rules, external integrations and persistence with their respective owners. Place tests and private assets beside the code they cover.
- Search existing code, dependencies, standard libraries and upstream interfaces before introducing an abstraction. Record material dependency decisions once.
- Keep shared definitions and validation with the module that owns them. Avoid generic utility dumping grounds and circular dependencies.
- Preserve public contracts, paths, imports, persisted formats and behavior during structural changes. Check references and run relevant tests after moves.
- Update the architecture map and remove obsolete guidance when ownership changes.

## Package guides

- Add a short README to a substantial module or directory when its responsibilities and main entry points are not obvious from its name. Do not create one for every small package, intermediate directory, fixture or asset folder.
- Explain what the area owns, its entry points, important implementation files and how callers reach it. Link related modules and authoritative contracts. Do not enumerate every file or duplicate field definitions and API documentation.
- Keep a single maintained component map at the natural architecture entry point. Use stable component identifiers and major relationships rather than a complete import graph. Reuse that map in change reviews if diagrams help; highlight changes against the base revision without adding review-specific status to the canonical map.
- Update guides when ownership, major entry points, paths or important call relationships change. Routine edits that preserve those do not require README updates.
