---
id: CH-213-open-questions
type: open-questions
title: Configuration choices affecting human acceptance
status: resolved
links: [CH-213]
---

# Configuration choices affecting human acceptance

Should switches such as `features.review` and `features.evidence` control optional guidance and reports while the existing tracked-candidate requirements stay in force? Applying those switches to the required review or evidence itself would change Cliewen's accepted contract. The recommended mapping keeps mandatory controls and offers the shared switches for optional behavior.

The maintainer approved preserving existing acceptance requirements as defaults and making optional steps configurable. Equivalent setting names must retain equivalent meaning. A change to mandatory review or evidence would require a separate acceptance-policy decision.
