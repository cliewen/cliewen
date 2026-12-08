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

Planning and context can use the existing native corpus paths and guidance homes. This proposal assumes no dependency on the later documentation and writing milestone. That milestone owns configurable documentation roots and documentation checks. Verify the two sets of controls together for their shared release after each can work on its own.

## Selected settings

| Key | Default for fresh and existing repositories | Effect and activation |
|---|---|---|
| `readiness.enabled`, `readiness.threshold` | `true`, `3` | Consequential tracked work can assess outcome clarity and delivery feasibility on a scale from 1 to 4. Use the lower score and a threshold from 2 to 4. The result directs attention to missing information. A required human answer remains a separate pause. |
| `contextSelection.mode`, `roots`, `exclude`, `maxFiles` | `guided`, `[]`, `[]`, `8` | Supplementary reads use explicit Markdown paths from repository indexes, with an empty root list meaning `docs`. Roots and exclusions are literal paths and the budget covers 1 to 100 distinct source files. Off suppresses supplemental source reads. `clue context` continues to read the governing corpus independently. |
| `features.planning` | `true` | Optional plan maintenance can be turned off. Required routing, proposals, evidence and answers still apply. Compare current and desired outcomes if that could change criteria or delivery order. |
| `learnings.enabled` | `false` | Permit a separately selected read from an existing capability design or contributor/operations guide. This can reach guidance outside the normal context slice. The setting does not change capture, create a collection, or depend on the later documentation settings. |
| Prototype | Selected per task | State the question and stop condition for a consequential experiment. Use the existing findings workflow. There is no configuration key. |

These settings take effect when the agent reads the workflow or invokes the optional reads. Loading defaults does not rewrite a fresh or existing repository. The native implementation uses explicit reads from existing records. It avoids OpenSpec ticket actions and a second home for reusable guidance.

## Challenge

The riskiest assumption is that a setting can reduce routine work without hiding the requirement that makes a difficult change safe to implement. A credible alternative is to keep native defaults, improve the guidance, and document the edition differences without adding settings that have no distinct use. Before choosing keys, map each proposed option to one operator decision and walk two cases through the existing and proposed paths using the same inputs. Revise or drop an option if a maintainer cannot tell what it changes, if it only restates an existing choice, or if it can hide a governing rule or bypass a required answer. A configuration can pass parser and default tests yet leave a maintainer unable to tell why an agent stopped or which single answer would let work resume.

## Proposed evidence

- On a routine, in-contract change, show that enabled guidance adds only relevant context and that optional planning, prototype and lesson work do not become prerequisites.
- On a tracked change where comparing the current and intended behavior changes a criterion or delivery order, show the selected sources, the missing answer, and how the work resumes after the human decision. Include an exclusion and a low readiness assessment so each boundary is exercised.
- Repeat the tracked case with optional readiness assessment and supplemental context guidance disabled. Verify that the agent still names the blocking choice, pauses before implementation and waits for the maintainer's answer. If the threshold is retained, also verify that a low score alone remains advisory when the required answers are already available.
- Exhaust the supplemental file budget and exclude a supplemental file before reading it. Show what counts towards the budget, which material gap remains, and how the agent pauses and resumes if that gap requires a human answer. Treat the budget as guidance unless the chosen implementation enforces file reads.
- Compare defaults, explicit opt-outs and invalid settings in a fresh project and an existing adopter. Confirm that effective acceptance policy, evidence obligations, and identity allocation are preserved. Record any human observation using what the person actually reports.
- Before introducing a lesson retrieval setting, demonstrate a targeted supplemental read it enables while the existing guidance paths still work with the setting off. Preserve the existing capture rules and document how the setting interacts with the separate documentation controls. If the setting has no distinct effect, return to the maintainer before changing the milestone's scope.
- Keep any future-shaping choice in the appropriate durable record when its outcome is known. Add or update the relevant capability and design guidance before shipping, with acceptance criteria and classified evidence for the selected behavior.

## Intent review

The intent-only review and independent judging completed on proposal commit `bb98dfed856e9775d24e5888993a5fdc61c840ec` against accepted base `54eca07354aabdd42f94cea3b1e8713a98e22efc`. It exposed two choices to resolve before implementation: milestone order and the home for retrieved lessons. It also exposed a missing negative scenario for the human decision boundary. This revision adds that scenario and proposes keeping lessons in existing guidance. The reviewer used the repository's parity inventory; the external edition's configuration reference was outside the reviewed snapshot. Confirm the exact external defaults and activation rules before committing to public settings.

The built-in review completed on proposal commit `42b074a2a4b64f12017591f61a815ef345798743` against accepted base `d984053075afdb547135b19288d31bf6fa6e8a70`. It identified four gaps: public defaults and activation, the distinct effect of lesson retrieval, the context-exhaustion case, and the boundary with the later documentation milestone. This revision records the proposed delivery boundary and adds evidence for the context and lesson cases. Before implementation, map every selected key to its default for fresh and existing projects, allowed values, activation point, opt-out and visible effect. The reviewer consulted the OpenSpec configuration documentation from `20f614efbc1663d6b21c10207a775afa05394ffb` outside the packet digest. The review did not exercise the installed OpenSpec runtime.

## Scenario checks

A prepared Windows trial used the locally built CLI and a disposable project. A routine README correction needed only its existing context and checks. Reading effective settings returned defaults and did not write a config file or retrieve supplemental sources.

For a finance export, the current result includes paid orders, but the request leaves refund treatment unspecified. Including refunded orders would change both the criterion and the test fixtures. The command returned an advisory score below threshold, skipped a private draft, read the current behavior, reported the budget limit on a later source and returned a selected contributor guide. The walkthrough paused on the refund treatment question. With readiness and supplemental context off, the optional results disappeared and the generated workflow continued to require an answer. In the walkthrough, a simulated answer to exclude refunds lets work resume with a criterion and positive and negative fixtures that distinguish paid orders from refunds. This was a CLI exercise and workflow walkthrough. It supplies no human observation or measured agent compliance.
