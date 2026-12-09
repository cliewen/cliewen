---
id: CH-218
type: change
title: Compose test results for an exact revision
status: open
links: [P-026, M-121, VIS-001]
---

# Compose test results for an exact revision

A maintainer preparing a candidate needs to see which tests ran, which revision they ran on, and where expected results are missing. This serves Cliewen's draft vision of durable intent and human acceptance by making execution results visible alongside the existing record of which tests prove each criterion.

## Proposed scope

- Compose reports from independent test runners for an explicitly selected Git revision. Show the runners and scope assessed, and distinguish failed tests, stale reports, incomplete reports, and missing expected results.
- Match outcomes to stable executable identities from the reference manifest for the selected revision. Keep positive and negative directions and required proof types distinct when reporting gaps. An execution report provides supplemental information. The manifest supplies attribution, and human observations remain in the proposal.
- Compare the OpenSpec edition's test placement, coverage, assertion review, lifecycle, proof types, and identity settings with Cliewen's existing contracts. Use optional guidance for choices the maintainer can make safely. Preserve fixed proof types, retirement rules, and allocated identities, including their historical spelling.
- Exercise fresh and existing project configurations. Host checks and the end-to-end rollout belong to the following milestone.

## Challenge

The main risk is that a passing report from one runner can look like complete evidence for a revision when another runner never reported or tested an older candidate. An alternative is to leave execution reports with the test frameworks and give maintainers a checklist for comparing them with the reference manifest. Before committing to the format, try two runner reports for a criterion requiring two proof types, then remove one report, substitute a report for the previous revision, and omit one expected executable from a reporting runner. Revise the design if any incomplete case appears fully assessed, or if composition depends on changing the reference manifest or running tests inside `clue validate`. Even complete results would fail the maintainer if they could not tell where to rerun a missing or failed test.

The [configuration inventory](../../docs/analysis/AN-039-configuration-parity-and-human-controls.md) identifies the parity gaps. The [framework-neutral evidence decision](../../docs/decisions/ADR-071-framework-neutral-evidence-export.md) establishes that repository-owned exporters attribute tests and that validation checks references and input freshness without executing tests.
