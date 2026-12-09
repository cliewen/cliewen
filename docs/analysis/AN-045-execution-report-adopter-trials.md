---
id: AN-045
type: analysis
status: active
links: [P-026, CAP-002, CAP-010]
title: Execution assessment in a fresh Go project and an existing JUnit project
---

# Execution assessment in a fresh Go project and an existing JUnit project

The execution reporting milestone requires evidence that projects can opt into assessment while preserving their reference manifest, identity history, and acceptance policy. Both trials used the CLI built from `73606b0` in disposable checkouts on prepared Windows with PowerShell, Git, and Go 1.26.5. Model2Diagram also used Gradle 9.5.1 and JDK 17. The adapters converted actual runner output into the [execution assessment format](../capabilities/CAP-002-validate/design.md#optional-execution-assessment) for the selected tests.

| Trial | Revisions and scope | Observed result |
|---|---|---|
| Fresh Go project | Initialized with `clue init`, seeded its ledger, and exported actual Go references at `032dfa73a6d083d2bc85e7579a57138abddd147b`. Declared two runner scopes at `9834e9e4e6743fd8dfc8ce2fcd75798b5b292325`. Separate `go test -count=1 -json` calls ran positive and negative Unit tests and an Integration test for the doubling function. | Both current reports passed. Omitting either runner failed and named the missing runner. An Integration report collected separately at the baseline revision was stale. Removing only the negative Unit result from an otherwise complete report identified that executable as missing. |
| Existing Model2Diagram project | Cloned accepted `main` at `e1976875fa852c82f935ce457f8a02b4bbd3be7e`. Declared `api` and `core` runner scopes at `642544c6259253e3320ed0edd1b256f59b7ef5a1`. Gradle ran the manifest's `ConfigTest.allOfModeDefaultsToMergeAndPreservesSelection` and `FactoryInteropTest.javaCanCreateConfigWithDefaults` tests. The trial converted their passing JUnit XML results to separate reports. | Both current reports passed. Omitting the core report failed and named `core` as missing. The first build with JDK 25 exposed a Java/Kotlin target mismatch. Running with JDK 17 resolved it without build-file changes. |

In both projects, `.clue/execution-scope.yaml` was the only tracked difference between the baseline and assessed commit. Comparing the Git blob IDs verified byte-for-byte preservation of `.clue/evidence.yaml`, `.clue/id-ledger.yaml`, and `.clue/acceptance.yaml` within each project. Both explicitly used human-controlled local acceptance on `main` before and after the trial. `clue validate --forbid-changes` passed on both assessed checkouts, and assessment left their tracked files clean. The fresh scope required results for two proof types, while the declared criterion itself retained its single Unit proof class.

This verifies the selected Go and JUnit scopes and preservation of local acceptance configuration in the prepared environment. The trials used temporary report adapters and did not exercise hosted PR acceptance, which belongs to the CI and end-to-end milestone.
