---
id: CH-215
type: change
title: Add native intent review before implementation
status: open
links: [P-026, M-118, VIS-001]
---

# Add native intent review before implementation

A maintainer should learn early when a proposal solves the wrong problem, exceeds its scope, adds an avoidable maintenance burden or depends on an untested assumption. This serves Cliewen's draft vision of durable intent and human acceptance. The maintainer chose to deliver intent review in Cliewen itself after a review of the planning proposal exposed a milestone dependency, competing homes for reusable guidance, and a missing test of the required human pause.

## Proposed behavior

Give Cliewen a built-in way to prepare an independent review of a committed tracked proposal before implementation when a consequential choice about intent, scope, maintainability or delivery is unsettled. Consider the proposal's desired outcome, relevant accepted decisions, credible alternatives, likely maintenance burden and proposed evidence. Bind the input and result to the proposal commit and accepted base. Surface concrete findings with their sources, consequences and suggested next action. Identify missing context or incomplete review explicitly, and record decisions and resulting proposal changes in the change workspace.

Cliewen should own the review input, result format and revision checks. The host can supply an independent reviewer without a dependency on a particular model, vendor, or separately installed skill. The reviewer supplies judgment for the maintainer. The existing final review of the implemented candidate and human acceptance continue to govern readiness. Update the review milestone to reflect this choice and retain the earlier provider trials as evidence.

## Challenge

The main risk is building a portable handoff that reviewers can process but that omits the governing context they need to challenge the proposal. A credible alternative is to rely on the current proposal challenge and ask for a separate human review on consequential changes. Test the smallest useful built-in flow against the original planning proposal and a routine case, with reviewers unaware of the pilot findings. Revise the design if the handoff cannot expose consequential questions with evidence or if routine work acquires an unnecessary review step. A correctly bound report can still fail the maintainer by producing a generic endorsement when the proposal is heading in the wrong direction.

## Proposed evidence

- Verify the review input and result against the same committed proposal and base, including stale, malformed and incomplete results.
- Exercise a consequential proposal and a routine change. Record findings that change the proposal or require a human choice, along with what the review could not establish.
- Show that a proposal review does not satisfy review of the implemented candidate or grant acceptance authority.

## What the pilot showed

A separate reviewer received the built-in packet for the original planning proposal `bb98dfed856e9775d24e5888993a5fdc61c840ec` against base `54eca07354aabdd42f94cea3b1e8713a98e22efc`. It reproduced questions about delivery order and where to maintain lessons. It also suggested isolating the low readiness and required human pause cases in the proposed evidence. The reviewer used the packet, without the prior review findings. It named missing external configuration and pilot acceptance context as limitations. The CLI accepted the report on that input and rejected it against the revised proposal. It also rejected an accepted revision with no tracked proposal, while ordinary validation continues to run independently.
