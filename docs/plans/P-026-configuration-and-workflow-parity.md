---
id: P-026
type: plan
status: active
links: [G-001, G-013, G-016, VIS-001]
title: Bring Cliewen configuration and workflow options closer to Cliewen for OpenSpec
---

# Bring Cliewen configuration and workflow options closer to Cliewen for OpenSpec

A maintainer moving between the editions should recognize the same choices and see which ones affect what a human must decide. Match names, values, and defaults where behavior is equivalent. Document differences where the existing Cliewen contract, its Go CLI, or its repository formats make the equivalent choice work differently. OpenSpec schemas and runtime integration are outside this plan.

| ID | Milestone and exit criterion | Status | Evidence |
|---|---|---|---|
| M-116 | **Configuration and approval map.** Document the equivalent, existing difference, or gap for every public setting. For each human control, name the trigger, decision maker, proof, and point where work resumes. Record which options can be changed without affecting acceptance. | done | [Configuration and human-control map](../analysis/AN-039-configuration-parity-and-human-controls.md) records the current behavior, gaps and resumption rules. |
| M-117 | **Configuration and setup profiles.** Preview Solo and Team choices for new and existing projects, show proposed writes and effects, and apply only selected recommendations. Test fresh setup, invalid settings, repeated application, supported upgrades, and preservation of existing policy and ID state. | done | Preview and profile save pass focused tests. An adopter upgrade preserved acceptance and allocation settings. An isolated 0.34.0 bundle migration updated only the skill entry points and CI caller, then reported no pending changes. |
| M-118 | **Review pull requests and local changes.** Evaluate a `clue review` workflow using the maintainer's `~/.agents/skills/pr-review` as a design reference. Cover hosted PRs and local changes, including documentation-only and mixed changes. Preserve tracked candidate review and provide a structured budget for optional passes. Verify the reviewed scope, blocking outcomes, incomplete runs, and follow-up review after fixes. | doing | The [review provider pilot](../analysis/AN-040-review-provider-pilot.md) tests revision binding and incomplete reports. The [native review comparison](../analysis/AN-041-native-review-comparison.md) measures first-pass findings and focused follow-up on repaired commits. |
| M-119 | **Planning and project context.** Add matching options for readiness, scope, context selection, prototypes, and lessons. Exercise a routine change and a change whose use situation or GAP analysis affects the criteria or delivery sequence. Preserve the existing rules for human decisions and observations. | todo | |
| M-120 | **Documentation and writing.** Add configurable docs roots, exclusions, links, metadata and Mermaid checks, and options for optional documentation, decisions, Humanizer and release notes. Verify advisory versus enforced results, default behavior, and preservation of required corpus records. | todo | |
| M-121 | **Evidence and testing.** Add revision-bound reports from multiple runners, assessed scope and missing-result diagnostics. Map test placement, types, coverage, assertion review, lifecycle, and identity settings to Cliewen's contracts. Check stale and incomplete inputs, multiple required proof types, and preservation of the existing reference manifest and ID history. | todo | |
| M-122 | **CI and end-to-end parity.** Inspect expected host checks without writing host settings. Verify representative local and PR acceptance workflows, update the public guide, and reconcile every setting and workflow feature against the inventory. | todo | |

## Release sequence

| Release | Milestones | What becomes available |
|---|---|---|
| Configuration and onboarding | M-116, M-117 | Validated settings and Solo and Team previews. Verify an upgrade with existing policy and IDs before publication. |
| Review | M-118 | Configurable review and any provider integration that passes the pilot while preserving candidate review. |
| Workflow and documentation | M-119, M-120 | Planning and context settings, writing controls and documentation checks. |
| Evidence and CI | M-121, M-122 | Execution report composition, test assessment and CI inspection. Release execution reporting separately if it is independently usable and verified. |

For each release, verify a fresh project and an existing adopter with customized settings. Check the effective human-acceptance requirements before and after the upgrade.

## Challenge

The main risk is that identical names hide different effects on acceptance. A viable alternative is to keep edition-specific configuration and publish an explicit mapping. Compare the effective behavior of a fresh project and an existing project before extending each option. Use a different name when the same setting cannot preserve meaning. Reject an upgrade that silently changes a project's acceptance policy, evidence obligations, or ID reservations.

## Review provider pilot

Run this pilot immediately after configuration and onboarding, before the planning, documentation, and evidence milestones. A review workflow available at that point can be exercised on each later delivery. Start with one hosted PR and one local change without a PR. Include a documentation-only change with a verifiable finding alongside mixed changes. Evaluate its separate intent and code reviews, blinded judge, and rebuttal on an exact committed candidate. Adapt its output to Cliewen findings and check the candidate and reviewed base before using a result. For uncommitted inputs, record the reviewed snapshot. For the tracked acceptance gate, require a clean review of the exact committed candidate. An incomplete report leaves the review requirement outstanding. Include a headless Windows smoke test that confirms reviewers can read their inputs and produce structured results. The provider needs no authority to post findings, accept a change, or change host settings. Use a full review for the first pass when appropriate and focus later passes on repairs and their affected references. Compare the extra time against actionable findings before making this a default.
