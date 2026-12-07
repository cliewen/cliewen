---
id: CH-214
type: change
title: Configure planning and project context
status: open
links: [P-026, M-119, VIS-001]
---

# Configure planning and project context

A maintainer switching between Cliewen editions should be able to predict how much context an agent will consult before implementation, what optional planning work it will do, and when a missing answer calls for a human decision. This advances the draft vision of durable intent that a machine can check before a human accepts it. The [configuration parity plan](../../docs/plans/P-026-configuration-and-workflow-parity.md) calls for recognizable options and explicit differences where the existing contracts differ. The [configuration inventory](../../docs/analysis/AN-039-configuration-parity-and-human-controls.md) identifies which human decisions and observations must survive those options.

## Proposed scope

| Area | Proposed behavior |
|---|---|
| Readiness | Offer an optional assessment of outcome clarity and delivery feasibility before tracked implementation. Compare OpenSpec's enabled assessment and threshold of 3 on a four-point scale with the native pause rules. A low assessment calls for identifying the missing fact, choice, or proof. Existing rules still govern when implementation must wait for a human. |
| Context selection | Use the native corpus, artifact identities, and existing `clue context` slices. Offer optional guided selection with roots, exclusions and a file budget for supplemental material. Governing requirements remain available even when supplemental context is off or excluded. A material context gap must be named before the agent proceeds on an assumption. |
| Planning and scope | Let maintainers disable optional planning maintenance. Preserve routing, the required tracked proposal and evidence, and human authority over scope changes. Use a short comparison of current behavior and intended outcome when knowing the gap could change criteria or delivery order. Keep routine work proportionate. |
| Prototypes | Keep prototypes optional and selected per task. Before a consequential experiment, state what it will test and what result would change the approach. Existing native findings carry reusable evidence. |
| Lessons | Make retrieval of a project-owned lesson collection opt-in. Read the index and selected applicable notes, preserve authored material, and keep accepted criteria and decisions authoritative. An unused facility needs no empty directory or lesson entry. |

Use the native configuration and skill entry points where they can express one consistent behavior. Compare equivalent names, values, activation conditions and defaults before choosing the public keys. OpenSpec schemas, ticket integrations, repository-wide documentation configuration, review-provider integration, and changes to acceptance policy belong outside this proposal.

## Challenge

The riskiest assumption is that a setting can reduce routine work without hiding the requirement that makes a difficult change safe to implement. A credible alternative is to keep native defaults, improve the guidance, and document the edition differences without adding settings that have no distinct use. Before choosing keys, map each proposed option to one operator decision and walk two cases through the existing and proposed paths using the same inputs. Revise or drop an option if a maintainer cannot tell what it changes, if it only restates an existing choice, or if it can hide a governing rule or bypass a required answer. A configuration can pass parser and default tests yet leave a maintainer unable to tell why an agent stopped or which single answer would let work resume.

## Proposed evidence

- On a routine, in-contract change, show that enabled guidance adds only relevant context and that optional planning, prototype and lesson work do not become prerequisites.
- On a tracked change where comparing the current and intended behavior changes a criterion or delivery order, show the selected sources, the missing answer, and how the work resumes after the human decision. Include an exclusion and a low readiness assessment so each boundary is exercised.
- Compare defaults, explicit opt-outs and invalid settings in a fresh project and an existing adopter. Confirm that effective acceptance policy, evidence obligations, and identity allocation are preserved. Record any human observation using what the person actually reports.
- Keep any future-shaping choice in the appropriate durable record when its outcome is known. Add or update the relevant capability and design guidance before shipping, with acceptance criteria and classified evidence for the selected behavior.
