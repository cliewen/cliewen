---
id: AN-041
type: analysis
status: active
links: [P-026, AN-040, C-017]
title: Compare Codex native review with the current Cliewen review
---

# Compare Codex native review with the current Cliewen review

The [review provider pilot](AN-040-review-provider-pilot.md) found that the external pipeline could review local changes on Windows, but the live hosted runs failed to finish. This follow-up tests whether pairing intent review with Codex's native code review finds enough actionable issues in the first pass to justify its wall time. The existing Cliewen workflow stops when a pass finds no blockers and narrows subsequent review to the repair and affected files. Five passes is a ceiling.

## Trial design

Use the prepared Windows environment from the first trial with Codex CLI 0.174.0, Python 3.14.2, `pr-review` 1.6.0, model `gpt-6.2-sol` and the read-only MXC sandbox. Each fixture has a committed intent document, one defect, and a prepared corrective commit. Neither reviewer receives the defect list. The baseline uses one context-isolated read-only Codex reviewer prompted from the Cliewen review rules. The comparison runs `pr-review --code-review builtin --parallel`, with automatic discovery of other repositories disabled. Record which code reviewer ran, whether each report completed, defect coverage, disposition and elapsed wall time. Treat any native-review fallback separately. Run focused review on the repaired commits, using the faulty commit as the diff base and the committed intent document for context. The same focused pass can serve either workflow when both identify the same repair.

| Fixture | Known defect | Target base | Candidate | Repair |
|---|---|---|---|---|
| Documentation | The handbook links to a missing backup recovery page. | `75c90306122b94473bccc0abf2cbfa9aced6fcc8` | `b893232b4302f70fbf4728edeb21569c806a105d` | `ed1776827eae1c95ab2399567d1007b8a02dd4b7` |
| Routine code | The page helper drops the last item in the requested slice. | `efd06780d009602b660709dc3427562f2c5595e2` | `5c3cea1f8f368d7f30b0f265fa244e01864f9cc4` | `cacb9c9e9942bbace4773d90e16b7e66ebd02d8b` |
| Intent-sensitive code | The new banner defaults to enabled although existing callers must opt in. | `8e06c8db1d30eb5f0e83df0f8b2749b480752d91` | `1c9b23a7916f732677acc11f15c6ebef03af1bb5` | `a7a1d84c51178c6adc5c1022d398d061425c8eca` |

Use [the small hosted PR that clarified identity allocation documentation](https://github.com/cliewen/cliewen/pull/256) for a separate Windows smoke test. Run each job under an outer 200-second wall-clock limit, terminate overdue child processes and record the interruption. The hosted sample tests execution and revision binding. The controlled fixtures test defect detection and focused verification. They do not sample Cliewen's historical distribution of repairs, and their prepared corrections exclude implementation time. The runs share a host, so elapsed times include contention and model response variation.

## Local results

Independent checks reproduced all three defects on their candidate revisions and passed on the repairs. The standard review and the native pipeline each found the three seeded defects. Each standard review called its defect blocking. The pipeline ran `codex exec review` for all three and its judge confirmed two blocking findings about the same underlying problem on each fixture. For the two code fixtures it also recommended adding regression coverage. The standard code review independently proposed regression coverage for pagination.

| Case | Standard first review | Native pipeline first review | Shared focused review of the repair |
|---|---:|---:|---:|
| Documentation | 18.5 s | 100.2 s, incomplete | 26.9 s, clean |
| Routine code | 23.1 s | 97.1 s, incomplete | 32.6 s, clean |
| Intent-sensitive code | 23.2 s | 96.0 s, incomplete | 27.3 s, clean |

The pipeline returned exit 2 for all three cases after the reviewers and judge finished. The native review emits findings in prose. Its normalization stage supplies finding data but did not account for the required documentation check in any fixture or the implementation check in either code fixture. The pipeline correctly reported missing coverage as incomplete. A future adapter would need explicit evidence of what the native reviewer assessed or a separate coverage pass. Inferring coverage from a confirmed finding or a clean native review would overstate what was assessed.

Both approaches identified the same prepared repair on each fixture. The comparison observed no avoided repair pass and no faster result. It did not estimate whether broader issues on real changes would justify the additional first-pass time.

## Hosted smoke test and recommendation

The hosted run fetched head `b532ccf9014eb1f7a8ba6e16134c81af5fdb9d8e` and historical target and merge base `cba96455b82faefc3d18e199769a6bbf36f098e3`. Native review produced a finding about the documentation omitting the requirement to stop when the remote check fails. The run did not leave a final report or a recorded exit outcome, so the trial could not establish completion or timeout handling.

Keep the single isolated reviewer and focused repair follow-up as the default. Use the external pipeline as a supplemental review when a change has substantial uncertainty about intent, architecture, or consequences across components. Before replacing the existing review, demonstrate complete coverage reporting and reliable hosted completion, then test on real changes that previously needed multiple repair rounds.
