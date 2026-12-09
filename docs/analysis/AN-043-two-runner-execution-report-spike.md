---
id: AN-043
type: analysis
status: active
links: [P-026, CAP-010]
title: Two test runners expose missing and stale execution results
---

# Two test runners expose missing and stale execution results

The test reporting milestone needs to distinguish a complete run from a partial report that contains only passing outcomes. This experiment informs the execution-report format and the diagnostics that tell maintainers what to rerun.

## Method

In a prepared Windows checkout with PowerShell and Go 1.26.5, run `go test -json -count=1 ./internal/ledger -run '^TestAC170_'` and `go test -json -count=1 ./internal/idalloc -run '^TestAC170_'` separately at `f51959718e1a060eefaa6da7db8f410e5e1e55a5`. Repeat the second command in a detached worktree at the previous revision, `33312414047df6234ff624065efea9a1e1db683a`. Each invocation supplies its own report. The temporary assessor records each checkout's revision and reads expected executable identities from the selected revision's manifest. The criterion requires Unit proof for preserving local lifecycle state when remote claims are merged. Its additional Integration reference exercises importing the remote high-water mark. The experiment explicitly expects both types, so it tests composition across types without claiming that the existing criterion requires Integration proof. [Identity allocation criteria](../capabilities/CAP-010-team-safe-identity-allocation/criteria.md)

## Observations

| Input | Result |
|---|---|
| Two reports for the selected revision | Complete for the declared scope. Both Unit tests and the Integration test passed. |
| Integration report withheld | Incomplete. The assessor named the missing Integration runner. |
| Passing Integration report from the previous revision | Incomplete. The assessor named the stale runner and reported its actual revision. |
| Current Unit report with the negative result removed | Incomplete. The assessor named the Unit runner, the ledger test file, and the executable that rejects conflicting identity metadata. |

Inferring expected scope from received reports would hide the absent runner. Checking only the criterion and proof type would hide the absent negative test because a positive Unit result was still present. The manifest contains the file, subject, proof type, and direction needed to identify the missing executable. Its single producer spans both test packages, so the assessor had to specify which runner was expected to report each part of the scope separately.

The experiment supports declaring expected runner scope independently of report arrival and comparing current-revision results at executable granularity. Both runners used Go, and the assessor used known package and test names to join the reports. Adapter interoperability, failed and interrupted runs, and public settings remain to be tested during implementation.
