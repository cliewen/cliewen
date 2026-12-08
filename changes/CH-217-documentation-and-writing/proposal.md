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

## Proposed check and writing boundaries

Run optional checks only when a maintainer invokes the checker or explicitly adds it to CI. An enabled advisory category reports findings and material coverage limits without failing. Enforcement fails on findings, incomplete assessment or empty assessed scope. With all categories off, report that no check ran and skip discovery. Reject invalid configuration as a command error. A missing root is incomplete. Keep the existing validation command and CI caller independent.

Use the optional check's explicit roots and fall back to `docs` when omitted. This differs from the OpenSpec edition's configurable `docsRoot` fallback. Scope settings do not move the native corpus. Allow a repository-local file existence check without reading an out-of-scope target's contents. A heading check requiring an out-of-scope or excluded file is incomplete. Define the supported Markdown and heading syntax in the design. Keep network link checks outside this change. Apply each matching metadata rule and verify overlapping rules.

Apply optional writing controls at their workflow points. Optional documentation and decision guidance run when deciding which lasting records would help the reader. Humanizer runs during writing when enabled and accessible. Required repository writing rules still apply. Review optional release notes at change closure, using the configured repository-relative destination only for optional notes. Verify the destination when it is used. Keep required release notes in the repository's established destination, including this project's user-facing changelog.

## Intent review

The built-in review completed on proposal commit `0aec36f74fa8aac7688195e48852d2a6339005f5` against base `9f520d3ae218d5b6dc1b5505c3b357feaf27971a`. It identified four gaps: Mermaid distribution, activation and empty scope, parity in scope and link coverage, and precedence of optional writing controls. The boundaries above address the last three. The parser decision remains open. The review used the OpenSpec configuration reference from `20f614efbc1663d6b21c10207a775afa05394ffb` as supplemental evidence outside the packet digest.

A prepared Windows probe used Node 24 and this source repository's installed Mermaid 11.16.0. It parsed a complete flowchart and rejected a flowchart with a missing edge target. This confirms those two cases with local guide dependencies. It supplies no installation or portability evidence for an adopter who has only the Go binary.

## Verification

The maintainer selected optional parser support. Cliewen checks an explicitly supplied Mermaid 11.16.0 package with adjacent jsdom 26.1.0 and requires Node.js 22.12 or newer for that optional runtime. On Windows with Node 24 and a separate pinned npm installation, the CLI accepted a flowchart with a formatted label and a mindmap, and reported a third malformed diagram. It left Mermaid assessment incomplete for a missing package, a mismatched version and a simulated hanging package. It invoked no parser for selected Markdown without a Mermaid fence. These exercises establish behavior on the prepared Windows environment.

Default advisory, explicit enforcement and all-off cases used disposable fixtures. A separate checkout disabled optional documentation checks and writing controls, chose an alternate note destination, then removed the required title from an existing goal. The optional checker performed no assessment and the required corpus validator still reported the missing title. The generated skill test guards required documentation, decisions, Humanizer rules and release-note destinations. Its assertions establish shipped instructions, not observed agent compliance.

## Challenge

The main risk is a green report that convinces the maintainer a broken guide was checked, or a switch that hides a required record from acceptance. One alternative is to keep the deterministic Go validator as it is and have projects run their existing documentation tools explicitly. Test the smallest useful path on the same fixtures under advisory and enforced settings. Include a broken link, invalid metadata, a malformed Mermaid block, an excluded file and an unavailable parser. Also exclude or disable an optional check for a deliberately broken required record, and show that the corpus still fails validation. Revise the design if a missing parser or unassessed scope can appear as a successful assessment, or if the proposed parser arrangement cannot preserve routine installation and use. Even a syntactically valid diagram and a working link can leave the reader unable to complete a task.

## Proposed evidence

- Compare default behavior and chosen settings on fresh and existing projects, including invalid values, repeatability, path aliases and symlinks, and preservation of existing planning settings and profile writes.
- Verify each category in advisory, enforced and off modes. Exercise scope limits, excluded link targets, headings and relative assets, malformed frontmatter and missing or failed Mermaid parsing.
- Exercise an optional writing change and a tracked change that still owes a corpus record, a decision, acceptance evidence or a release note. Confirm that the controls leave required work visible and that the writing agent reports a skipped or unavailable optional step accurately.
