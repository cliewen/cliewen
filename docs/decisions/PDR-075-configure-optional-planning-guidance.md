---
id: PDR-075
type: decision
status: inferred
author: agent
accepted-by: []
binds: adopter
links: [CAP-007, G-016]
title: Configure optional planning guidance without changing human decisions
---

# Configure optional planning guidance without changing human decisions

Adopters can configure advisory readiness, supplemental context, optional plan upkeep and retrieval of existing guidance. Stop for a material human answer even when optional guidance is disabled. Readiness is an assessment of what is known, and its score alone triggers no pause.

Use the native corpus for governing context and the existing homes for reusable guidance. A separate lesson collection would give projects another place to maintain the same instructions. The optional read lets a caller retrieve one relevant lesson outside the regular context slice. Prototypes remain per-task experiments with a known question and stop condition.

The [verification and planning flow](../design/README.md) shows where this applies. The [tracked workflow source](../../internal/skills/source/skills/clue-delta.md.tmpl) and [planning workflow source](../../internal/skills/source/skills/clue-plan.md.tmpl) carry the behavior to adopters.
