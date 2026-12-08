---
id: CH-216
type: change
title: Review the intent of implemented changes before acceptance
status: open
links: [VIS-001]
---

# Review the intent of implemented changes before acceptance

Before asking someone to accept a change, identify gaps between the requested outcome and the committed result, including missing behavior, scope creep and avoidable maintenance burdens. This plan-less change serves Cliewen's draft vision of durable intent and human acceptance. It extends the proposal review introduced by the [built-in intent review design](../../docs/capabilities/CAP-009-product-intent/design.md).

Add a candidate mode to the existing command so any committed change can be reviewed, including direct work with no tracked proposal and tracked work whose proposal has already been digested. Bind the report to the exact candidate, comparison base and selected context. The reviewer accesses that committed range in the repository. For tracked work the existing final reviewer covers intent alongside correctness and evidence in the same pass, using accepted requirements and the proposal retained in Git history. Follow-up review checks what the fixes affected. Direct work may request the same intent assessment. The maintainer still decides acceptance and any material change of direction.

## Challenge

The main risk is duplicating review work or overlooking scope creep because the reviewer sees only a review packet. A credible alternative is to keep the current CLI and make intent more explicit in the final review brief alone. Exercise a direct change without a proposal and a digested tracked candidate. Verify that the reviewer can recover both the committed range and the intended outcome, and that stale results are refused. Revise the handoff if a reviewer can complete it without consulting the candidate or claim coverage without enough evidence of intent. A syntactically valid report can still fail the maintainer by endorsing the wrong outcome.

## Verification

The CLI integration test prepares and checks a documentation-only direct commit and a tracked candidate whose proposal was removed by the digest. A separate test checks both modes on the same commit, then advances the candidate and checks that the original result is stale. The shipped final-review instructions direct the reviewer to consult the committed range and the proposal retained in history in the same pass.
