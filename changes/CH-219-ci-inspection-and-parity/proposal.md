---
id: CH-219
type: change
title: Inspect required CI checks and verify both acceptance workflows
status: open
links: [P-026, M-122, VIS-001]
---

# Inspect required CI checks and verify both acceptance workflows

A maintainer preparing a repository for pull-request acceptance needs to know whether the Git host requires the checks they expect. A workflow file describes what the repository runs. The host's accepted policy determines which checks can block a merge. This change serves Cliewen's draft vision of a verifiable connection between durable intent and human acceptance by making those observations available without editing the host.

## Proposed scope

- Inspect selected expected checks on GitHub.com for a named branch. Use the applicable branch rules and classic branch protection. Preserve observed app bindings where available. Distinguish observed requirements, missing requirements, and requirements that could not be determined. Report the scope of the inspection and communication failures.
- Exercise representative local and pull-request acceptance workflows. Compare the effective policies and demonstrate which evidence each exercise can establish. Use disposable fixtures and authorized read-only host observations. Any hosted exercise that would need a new repository, PR or policy change needs separate authorization.
- Reconcile the remaining settings and workflow features against the configuration inventory and update the public guide. Preserve the deterministic corpus check and the maintainer's acceptance decision.

## Challenge

The risk is a green report that implies a check blocks every merge even when host data is partial, a requirement is bound to another app, or a ruleset allows bypass. A credible alternative is to document a manual inspection using the host's read-only commands. Before choosing a report interface, compare real GitHub responses with controlled fixtures for an enforced requirement, an explicitly unprotected branch, and inaccessible or truncated policy data. Reconsider the approach if the inspector cannot report the unknown cases without implying enforcement. A technically accurate inventory would still fail the maintainer if it hid which source or visibility gap explained an unexpected result.

The [configuration inventory](../../docs/analysis/AN-039-configuration-parity-and-human-controls.md) identifies host inspection as a read-only comparison. The [execution reporting trials](../../docs/analysis/AN-045-execution-report-adopter-trials.md) verified preservation of local acceptance and leave hosted PR acceptance for this milestone. This change branches from the locally accepted execution-reporting revision `de3c3c89d6374cedee68d3c357cd0ff5834680ad`.
