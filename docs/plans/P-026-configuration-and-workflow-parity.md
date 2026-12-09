---
id: P-026
type: plan
status: completed
links: [G-001, G-013, G-016, VIS-001]
title: Bring Cliewen configuration and workflow options closer to Cliewen for OpenSpec
---

# Bring Cliewen configuration and workflow options closer to Cliewen for OpenSpec

A maintainer moving between the editions should recognize the same choices and see which ones affect what a human must decide. Match names, values, and defaults where behavior is equivalent. Document differences where the existing Cliewen contract, its Go CLI, or its repository formats make the equivalent choice work differently. OpenSpec schemas and runtime integration are outside this plan.

| ID | Milestone and exit criterion | Status | Evidence |
|---|---|---|---|
| M-116 | **Configuration and approval map.** Document the equivalent, existing difference, or gap for every public setting. For each human control, name the trigger, decision maker, proof, and point where work resumes. Record which options can be changed without affecting acceptance. | done | [Configuration and human-control map](../analysis/AN-039-configuration-parity-and-human-controls.md) records the current behavior, gaps and resumption rules. |
| M-117 | **Configuration and setup profiles.** Preview Solo and Team choices for new and existing projects, show proposed writes and effects, and apply only selected recommendations. Test fresh setup, invalid settings, repeated application, supported upgrades, and preservation of existing policy and ID state. | done | Preview and profile save pass focused tests. An adopter upgrade preserved acceptance and allocation settings. An isolated 0.34.0 bundle migration updated only the skill entry points and CI caller, then reported no pending changes. |
| M-118 | **Review proposal intent before implementation.** Give maintainers a built-in way to send a consequential proposal and its governing context to an independent reviewer. Bind its findings to the proposal and base, report stale or incomplete results, and preserve final candidate review and human acceptance. | done | The [provider pilot](../analysis/AN-040-review-provider-pilot.md) and [code review comparison](../analysis/AN-041-native-review-comparison.md) informed the choice. The [built-in proposal review trial](../analysis/AN-042-built-in-proposal-review-trial.md) records the planning and routine exercises. |
| M-119 | **Planning and project context.** Add matching options for readiness, scope, context selection, prototypes, and lessons. Exercise a routine change and a change whose use situation or GAP analysis affects the criteria or delivery sequence. Preserve the existing rules for human decisions and observations. | done | The [planning guidance decision](../decisions/PDR-075-configure-optional-planning-guidance.md) records the settings boundary. The routine and finance export fixtures exercised advisory readiness, source limits and lesson retrieval. The [focused context criteria](../capabilities/CAP-007-focused-context/criteria.md) link the executable checks for configuration and selection. |
| M-120 | **Documentation and writing.** Add configurable docs roots, exclusions, links, metadata and Mermaid checks, and options for optional documentation, decisions, Humanizer and release notes. Verify advisory versus enforced results, default behavior, and preservation of required corpus records. | done | The [documentation check design](../capabilities/CAP-002-validate/design.md#optional-documentation-checks) records the scope and parser boundary. Tests cover advisory and enforced checks and preserved writing settings. A prepared Windows exercise used the pinned parser and verified that disabled optional controls leave corpus validation in effect. |
| M-121 | **Evidence and testing.** Add revision-bound reports from multiple runners, assessed scope and missing-result diagnostics. Map test placement, types, coverage, assertion review, lifecycle, and identity settings to Cliewen's contracts. Check stale and incomplete inputs, multiple required proof types, and preservation of the existing reference manifest and ID history. | done | The [testing settings comparison](../analysis/AN-044-testing-settings-parity.md) maps workflow choices to existing proof obligations. The [Go and JUnit trials](../analysis/AN-045-execution-report-adopter-trials.md) verified revision and per-test diagnostics, with identical reference manifests, identity ledgers, and acceptance policies before and after opting in. |
| M-122 | **CI and end-to-end parity.** Inspect expected host checks without writing host settings. Verify representative local and PR acceptance workflows, update the public guide, and reconcile every setting and workflow feature against the inventory. | done | The [acceptance exercises](../analysis/AN-046-local-and-pr-acceptance-exercises.md) checked local preflight and merge history, historical PR CI, and the draft and ready validation paths. The [configuration reconciliation](../analysis/AN-047-configuration-parity-reconciliation.md) maps the shipped settings and guide. Read-only GitHub probes distinguished observed requirements from missing requirements and incomplete policy data. |

## Release sequence

| Release | Milestones | What becomes available |
|---|---|---|
| Configuration and onboarding | M-116, M-117 | Validated settings and Solo and Team previews. Verify an upgrade with existing policy and IDs before publication. |
| Review | M-118 | Built-in intent review for consequential proposals, followed by the existing final candidate review. |
| Workflow and documentation | M-119, M-120 | Planning and context settings, writing controls and documentation checks. |
| Evidence and CI | M-121, M-122 | Execution report composition, test assessment and CI inspection. Release execution reporting separately if it is independently usable and verified. |

For each release, verify a fresh project and an existing adopter with customized settings. Check the effective human-acceptance requirements before and after the upgrade.

## Challenge

The main risk is that identical names hide different effects on acceptance. A viable alternative is to keep edition-specific configuration and publish an explicit mapping. Compare the effective behavior of a fresh project and an existing project before extending each option. Use a different name when the same setting cannot preserve meaning. Reject an upgrade that silently changes a project's acceptance policy, evidence obligations, or ID reservations.

## Review provider pilot

The provider pilot assessed local changes and attempted hosted reviews. The comparison also tested a combined intent and code review, which took longer on the three controlled cases and left incomplete reports. On the planning proposal, an isolated intent review questioned the delivery order, the home for reusable guidance, and whether the proposed evidence covered an existing human pause. That result led to a built-in proposal review. The planning proposal was deferred so the new review flow could be used before its implementation.
