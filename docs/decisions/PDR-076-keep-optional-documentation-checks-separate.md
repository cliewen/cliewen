---
id: PDR-076
type: decision
status: inferred
author: agent
accepted-by: []
binds: adopter
links: [CAP-002, CAP-004, G-001]
title: Keep optional documentation checks and writing controls separate from corpus obligations
---

# Keep optional documentation checks and writing controls separate from corpus obligations

Adopters explicitly invoke the optional Markdown checker. Selection and enforcement apply to its report. The regular corpus judge and required records continue to follow their existing rules.

Mermaid syntax checking is opt-in. The maintainer supplies a trusted installation with pinned Mermaid and DOM package versions. The checker reports incomplete when it cannot assess a requested diagram. This allows projects to check published diagrams without requiring a Node runtime for the ordinary Cliewen installation.

Optional writing and release note settings guide the agent where the repository leaves discretion. The repository's required records, proofs, decisions, writing requirements and release note destination continue to govern. The [documentation check design](../capabilities/CAP-002-validate/design.md#optional-documentation-checks) defines the report, and the [tracked workflow source](../../internal/skills/source/skills/clue-delta.md.tmpl) carries the writing behavior to adopters.
