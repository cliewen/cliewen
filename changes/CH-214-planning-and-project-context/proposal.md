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
| Lessons | Prefer opt-in retrieval of applicable guidance from its existing homes: capability design for capability-specific discoveries and contributor or operations guidance for repository tooling. Keep accepted criteria and decisions authoritative. A separate collection would require identifying material that lacks an appropriate home and deciding how maintainers keep it current. |

Use the native configuration and skill entry points where they can express one consistent behavior. Compare equivalent names, values, activation conditions and defaults before choosing the public keys. OpenSpec schemas, ticket integrations, repository-wide documentation configuration, review-provider integration, and changes to acceptance policy belong outside this proposal.

## Challenge

The riskiest assumption is that a setting can reduce routine work without hiding the requirement that makes a difficult change safe to implement. A credible alternative is to keep native defaults, improve the guidance, and document the edition differences without adding settings that have no distinct use. Before choosing keys, map each proposed option to one operator decision and walk two cases through the existing and proposed paths using the same inputs. Revise or drop an option if a maintainer cannot tell what it changes, if it only restates an existing choice, or if it can hide a governing rule or bypass a required answer. A configuration can pass parser and default tests yet leave a maintainer unable to tell why an agent stopped or which single answer would let work resume.

## Proposed evidence

- On a routine, in-contract change, show that enabled guidance adds only relevant context and that optional planning, prototype and lesson work do not become prerequisites.
- On a tracked change where comparing the current and intended behavior changes a criterion or delivery order, show the selected sources, the missing answer, and how the work resumes after the human decision. Include an exclusion and a low readiness assessment so each boundary is exercised.
- Repeat the tracked case with optional readiness assessment and supplemental context guidance disabled. Verify that the agent still names the blocking choice, pauses before implementation and waits for the maintainer's answer. If the threshold is retained, also verify that a low score alone remains advisory when the required answers are already available.
- Compare defaults, explicit opt-outs and invalid settings in a fresh project and an existing adopter. Confirm that effective acceptance policy, evidence obligations, and identity allocation are preserved. Record any human observation using what the person actually reports.
- Keep any future-shaping choice in the appropriate durable record when its outcome is known. Add or update the relevant capability and design guidance before shipping, with acceptance criteria and classified evidence for the selected behavior.

## Intent review

The intent-only review and independent judging completed on proposal commit `bb98dfed856e9775d24e5888993a5fdc61c840ec` against accepted base `54eca07354aabdd42f94cea3b1e8713a98e22efc`. It exposed two choices to resolve before implementation: milestone order and the home for retrieved lessons. It also exposed a missing negative scenario for the human decision boundary. This revision adds that scenario and proposes keeping lessons in existing guidance. The reviewer used the repository's parity inventory; the external edition's configuration reference was outside the reviewed snapshot. Confirm the exact external defaults and activation rules before committing to public settings.
