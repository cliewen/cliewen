---
id: CH-217
type: change
title: Configure documentation checks and writing guidance
status: open
links: [P-026, M-120, VIS-001]
---

# Configure documentation checks and writing guidance

Maintainers should be able to check the Markdown their project publishes and choose which optional writing steps fit the work. This advances Cliewen's draft vision of durable intent and human acceptance. The [configuration parity plan](../../docs/plans/P-026-configuration-and-workflow-parity.md) calls for recognizable settings while preserving the records and evidence required by Cliewen.

## Proposed scope

- Add a read-only documentation check for selected repository-relative Markdown files and directories. Start with `docs` when no optional root is selected. Apply literal exclusions before reading, refuse paths outside the repository and report unavailable or omitted scope. Supplemental context selection remains independent.
- Check local Markdown links, optional frontmatter and project metadata rules, and fenced Mermaid syntax. Distinguish findings, incomplete checks, disabled checks and empty scope. Start with advisory defaults. An enforced category fails on a finding or incomplete result. Report a missing or unusable Mermaid parser explicitly. Document any link or diagram syntax the checker cannot assess and give incomplete results when it prevents a configured check.
- Give adopters controls for optional documentation, decision records, diagrams, Humanizer and release note guidance. A selected release-note destination refers to this repository's authored notes. Existing mandatory corpus artifacts, decisions, evidence, and release obligations keep their established authority.
- Keep the supplemental checker separate from the mandatory `clue validate` verdict. An optional root or exclusion applies to the documentation check. The corpus still uses its existing discovery and validation rules. Compare names, accepted values, defaults and activation with the OpenSpec edition before committing to public settings.

The [configuration inventory](../../docs/analysis/AN-039-configuration-parity-and-human-controls.md) describes the candidate settings. Cliewen for OpenSpec documents advisory link, metadata and Mermaid checks, explicit document roots and exclusions, and optional writing controls. Its documented Node and parser dependencies are comparison evidence for the design decision.

## Challenge

The main risk is a green report that convinces the maintainer a broken guide was checked, or a switch that hides a required record from acceptance. One alternative is to keep the deterministic Go validator as it is and have projects run their existing documentation tools explicitly. Test the smallest useful path on the same fixtures under advisory and enforced settings. Include a broken link, invalid metadata, a malformed Mermaid block, an excluded file and an unavailable parser. Also exclude or disable an optional check for a deliberately broken required record, and show that the corpus still fails validation. Revise the design if a missing parser or unassessed scope can appear as a successful assessment, or if the proposed parser arrangement cannot preserve routine installation and use. Even a syntactically valid diagram and a working link can leave the reader unable to complete a task.

## Proposed evidence

- Compare default behavior and chosen settings on fresh and existing projects, including invalid values, repeatability, path aliases and symlinks, and preservation of existing planning settings and profile writes.
- Verify each category in advisory, enforced and off modes. Exercise scope limits, excluded link targets, headings and relative assets, malformed frontmatter and missing or failed Mermaid parsing.
- Exercise an optional writing change and a tracked change that still owes a corpus record, a decision, acceptance evidence or a release note. Confirm that the controls leave required work visible and that the writing agent reports a skipped or unavailable optional step accurately.
