---
id: CH-214-open-questions
type: open-questions
title: Open questions for planning and project context
status: open
links: [CH-214]
---

# Open questions for planning and project context

## When should planning implementation start?

The [active plan](../../docs/plans/P-026-configuration-and-workflow-parity.md) puts the review pilot before planning implementation. The maintainer authorized a planning proposal and an intent review while that pilot remains open. Before implementation, the maintainer can finish the earlier pilot first, as the reviewer recommends, or authorize a revised sequence that names when the remaining hosted and review-integration checks will run.

The maintainer selected a native Cliewen intent review for the review milestone. It should independently challenge a proposal's intent, scope, maintainability and consequential assumptions before implementation when these are uncertain. The existing final candidate review continues to cover the implemented change. The external `pr-review` skill served as the pilot and will not be adopted as the implementation. A separate tracked change under the existing review milestone should define and deliver the native feature.

The maintainer chose to defer this proposal so the native intent review change can start first. The proposal, identity reservation and review history remain on `ch-214-planning-and-project-context`. After the native feature is accepted, reconcile this proposal with the accepted base and use the built-in review before asking to start implementation.

## Where should optional lesson retrieval look?

The [guidance capture decision](../../docs/decisions/PDR-062-guidance-capture-has-an-eligibility-bar-and-no-new-type-yet.md) keeps reusable discoveries in capability design and contributor or operations guidance, where maintainers already look. The revised proposal recommends retrieving material from those homes. A separate indexed collection would require a distinct purpose and a decision about when to update each location.

## Would a readiness score change a maintainer's next action?

Before selecting settings, compare the numeric threshold with Cliewen's existing explanation of a missing answer or fact. Keep the score only if it gives the maintainer a distinct decision they can act on while preserving existing rules for required human answers.
