---
id: PDR-074
type: decision
status: inferred
author: agent
accepted-by: []
binds: adopter
links: [CAP-009, C-017, G-016]
title: Review implemented intent in the existing final pass
---

# Review implemented intent in the existing final pass

The final tracked review compares the committed result with the intended outcome, approved scope and governing decisions. Use the same pass that reviews correctness and evidence. Repair clear mismatches through the existing loop and ask the maintainer to decide material questions of intent when they arise. The handoff reports how the candidate serves the agreed intent.

Offer candidate intent review for any committed change, including direct work without a proposal. A separate mandatory intent pass would repeat the same diff review after implementation. An optional early proposal review remains useful when the direction is still open. The [product intent design](../capabilities/CAP-009-product-intent/design.md) describes the two command modes.

The [verification skill source](../../internal/skills/source/skills/clue-verify.md.tmpl) carries the decision into adopter projects.
