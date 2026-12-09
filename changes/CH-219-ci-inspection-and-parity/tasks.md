---
id: CH-219-tasks
type: tasks
title: Plan CI inspection and acceptance workflow exercises
status: open
links: [CH-219]
---

# Plan CI inspection and acceptance workflow exercises

- [x] Record the proposed scope and challenge whether partial host data can be recognized reliably.
- [x] Compare GitHub's read-only responses with the OpenSpec edition's inspection behavior. Bound the first implementation to GitHub.com status-check requirements and record the visibility limits.
- [x] Define how the policy assessment distinguishes observed, missing and unknown requirements (AC-265) and reports ruleset bypass visibility (AC-266).
- [x] Exercise the policy assessment with controlled GitHub responses, including app bindings, incomplete pages, denied reads and missing bypass details (AC-265, AC-266).
- [x] Connect the policy assessment to bounded read-only GitHub requests and the CLI. Verify target confirmation, pagination and reporting with controlled responses and read-only GitHub probes (AC-265, AC-266).
- [x] Exercise local and PR acceptance workflows and record the results and their host enforcement limits in the [acceptance exercises](../../docs/analysis/AN-046-local-and-pr-acceptance-exercises.md).
- [x] Reconcile the settings and workflow features against the [configuration inventory](../../docs/analysis/AN-047-configuration-parity-reconciliation.md) and update the public guide with the tested workflows and limitations.
