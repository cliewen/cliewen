---
id: AN-040
type: analysis
status: active
links: [P-026, AN-039, G-016]
title: Review provider pilot for hosted and local changes
---

# Review provider pilot for hosted and local changes

The [configuration parity plan](../plans/P-026-configuration-and-workflow-parity.md) calls for testing whether an external reviewer can assess the exact change Cliewen will hand to a human. The main risk is treating a successful process or a report with no findings as a clean review after a stage failed, findings remain, or the candidate or target base moved.

## Trial

This was a prepared Windows PowerShell trial with Python 3.14.2, Codex CLI 0.174.0, Git for Windows, authenticated GitHub CLI access and the maintainer's installed `pr-review` 1.6.0 (reported skill digest `c8b913156af10b7754a9a3bd9c19dc0ce6abc3f3f26c1beb0196542584790a46`). Cliewen's starting revision was `54eca07354aabdd42f94cea3b1e8713a98e22efc`. The trials disabled automatic discovery of other repositories. The provider ran locally and did not publish results, change host settings or accept a candidate.

- The mixed change was [PR #262, making local acceptance the default](https://github.com/cliewen/cliewen/pull/262). The provider selected historical target base and merge base `228e541f8e187d5d763e276adfd692556de3ffeb` and fetched PR head `63c7060ce8ac05698846006792d5c6d31d53adb0`. The diff included Go code, generated skills and documentation.
- The documentation-only change was a disposable Git repository. The README linked to `backups/missing.md` even though the restore instructions existed at `backups/restore.md`. Its target and merge base were `f38aa4a16fae48e08586b431da292fc3fa64785d` and its committed head was `a66917f2dcbdc3ed04698cd473d0a68befa7b293`. The expected consequence was that a reader could not reach recovery instructions.
- The default headless configuration produced incomplete reports for both inputs. Neither reviewer returned structured findings. The intent reviewers reported failed shell approvals while trying to read their prompts. Zero findings in those reports gave no evidence of a clean review.
- With the provider's documented read-only MXC configuration, both local reviewers read the fixture and the judge completed. The report found the broken link twice, classified both findings as nonblocking and recommended approval with fixes. Two findings for one broken link expose a deduplication gap in this run. The report also noted that the destination file contained only a heading.
- A follow-up against the same base reviewed committed repair `f1ace831c503d01b4ed14b4f69f3aa3030bd47bd`. The two findings now concerned the missing recovery steps. The new link resolved and the reader still could not restore a backup from the linked instructions. The provider ran both complete local reviews over the full diff, taking 111 and 115 seconds respectively with the same observed model for review and judging. This did not measure a focused follow-up, independent model behavior or improvement over the existing Cliewen review.
- A simulated end-to-end run on the mixed PR completed with the same head and historical base, exercised rebuttal, and reported that the hosted head still matched. A current head on a merged PR says nothing about whether its historical base matches today's integration branch.
- The read-only MXC retry on that PR read the inputs but stayed in intent review for over four minutes despite a configured 120-second per-stage timeout. The trial stopped the process without a report. A wrapper would need a reliable wall-clock limit, cleanup of child processes and a recorded incomplete result when the provider hangs.
- A smaller mixed trial used [PR #255, tightening the conditions for local identity allocation](https://github.com/cliewen/cliewen/pull/255), with head `f1843b593efdf9f9bd5ca5dd9a0e761e52525231` and historical target and merge base `bab165b61d21143ba0e1666d39ba3b26cacab309`. Intent and code reviewers ran in parallel, accessed the inputs and remained in progress after two minutes despite a 90-second per-stage timeout. That run was also stopped without a report. The live hosted path remains unverified on this environment.
- With canned reviewer responses, a completed run returned exit 0 while reporting two blockers and one decision. A failed code stage produced an incomplete report with intent results still present. A separate canned run exercised the blinded judge, both rebuttals and the second judging stage. After correcting the link in the working tree, a clean simulated run reported snapshot `0d11d85a7d2d1d9a71f2b53627f0394e5ed9b072` against the same base. The committed head remained `a66917f2dcbdc3ed04698cd473d0a68befa7b293`. Neither the original report nor the clean snapshot report matches the later committed repair. These runs exercised report handling and snapshot identity. The canned findings and clean result do not establish review quality.

## Implications for Cliewen

An optional provider should start as an advisory workflow. Keep the existing tracked review until a controlled trial shows that a provider can read the snapshots and produce a complete report with actionable findings at acceptable cost. The broken recovery link and its repair were the cheapest useful check of that assumption. Both local reports completed and identified a genuine problem, but each reported it twice and allowed approval while the recovery path was still unusable. The hosted trials also failed to complete. These results rule out enabling the provider by default on the strength of this pilot.

A future adapter needs separate fields for target base, merge base, candidate revision or working-tree snapshot, completion, and finding disposition. The provider's exit code alone is insufficient. A mandatory pass must account for missing stages and blockers, then reconcile the report with the current exact committed candidate and target base. A newer head, an advanced target base or a working-tree snapshot cannot establish readiness for the current committed candidate. Human acceptance remains a separate decision.

Budget optional work separately from the required tracked review. Count complete review passes over successive candidate revisions separately from a provider's internal judging and rebuttal rounds. Record passes used and blockers still open. Focus a repair pass on the repair and affected references when the scope can be established. If the optional budget is exhausted, show the remaining findings and preserve the existing human decision about further required passes.
