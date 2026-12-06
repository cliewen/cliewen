---
id: CH-213
type: change
title: Bring Cliewen configuration closer to Cliewen for OpenSpec
status: open
links: [P-026, M-116, M-117, VIS-001]
---

# Bring Cliewen configuration closer to Cliewen for OpenSpec

A maintainer moving between the two editions should recognize the settings and understand when Cliewen needs a human decision. It serves Cliewen's draft vision of durable intent that a machine can check (VIS-001). Use Cliewen's Go CLI, corpus, and shipped skills.

## Configuration inventory

| Settings in Cliewen for OpenSpec | Work in Cliewen |
|---|---|
| Solo and team profiles | Preview recommendations for acceptance and identity coordination. Use the existing policy files and commands for applying decisions. |
| `ciInspection` | Compare selected required checks with observed host policy. Report unknowns and keep changes to host settings subject to authorization. |
| `documentationChecks`, `docsRoot` | Map roots, exclusions, links, metadata rules and Mermaid checks to Cliewen's corpus and guides. Keep mandatory corpus validation authoritative. |
| `contextSelection`, `readiness` | Add scoped guidance and limits to the native context and tracked-change entry points. Explain which missing information requires an answer. |
| `review.maxRounds`, `features.review` | Expose the review budget while retaining existing overrides and the reviewed-candidate boundary. Map optional review guidance separately from the required tracked review. |
| `learnings`, `writing.humanizer`, `releaseNotes` | Add matching choices for optional lesson retrieval, the writing skill and release-note destinations. Preserve existing source repository obligations and shipped readable-reference guidance. |
| `features.documentation`, `features.decisions`, `features.mermaid`, `features.planning` | Apply switches to optional work. Determine which existing corpus and decision obligations still apply. |
| `features.evidence`, `evidence.report` | Offer a separate revision-bound execution report with composition and scope diagnostics. Cliewen's test-reference manifest remains the source of attribution. |
| `ac.capabilities`, `ac.padding` | Map to the existing namespace registry and allocator. Compare configuration affordances while preserving allocated identities and historical spellings. |
| `testing.placement`, `testing.quality`, `testing.lifecycle`, `testing.types` | Add per-task or end-of-change guidance, configurable coverage and assertion review, lifecycle checks and type requirements. Check each option against existing positive/negative evidence, fixed proof types and retirement rules. |

## Where Cliewen currently needs a human

| Trigger | Who acts and what Cliewen does |
|---|---|
| Open an actionable milestone after orientation | The owner chooses which milestone to start. An active plan can guide the choice, and a draft plan stays proposed. |
| Choose a work route or opt into a spec-first pause | The agent recommends a route. The owner chooses tracked work when the contract changes and may ask to review the proposal before implementation. Continue through ordinary work after that choice. |
| A material question blocks work or evidence invalidates the plan | The agent records the question and its options, then pauses the affected work until the owner decides. Starting from an unaccepted dependency also requires explicit authorization. |
| A proposed use case or inferred product intent needs a decision | The human decides whether a durable use case earns its place and confirms inferred intent. Agent-authored decisions can become binding through integration while only explicit human approval marks them verified. |
| A criterion declares Human proof | A human performs or reports the observation. The agent records its conditions, outcome and limits in the proposal before the workspace is removed. This observation supplies evidence for the criterion. |
| Blocking review findings remain when the pass budget is spent | The agent runs checks and review automatically, repairs findings within the budget and asks the human whether to run further passes when the budget is spent. The candidate stays unready while blockers remain. |
| PR enforcement is missing, inadequate or unknown | The agent reports what it observed and proposes actions. Only explicit authorization permits changes to host settings. If the owner declines or defers enforcement, the handoff discloses that decision. |
| A tracked candidate is ready | Under local acceptance, the owner accepts the exact candidate and base or delegates execution with a matching approval record. Under PR acceptance, the human-controlled merge accepts the change. Automated checks and review establish readiness. |
| Acceptance policy, publication or upgrade | The owner changes acceptance policy under the currently accepted policy. Under local acceptance the maintainer authorizes publishing the change branch or opening a PR. Direct integration pushes and coordinated upgrades require the applicable explicit authorization. |

Sources include the [routing rules](../../AGENTS.md), [review and acceptance boundary](../../internal/skills/source/shared/review-boundary.md.tmpl), [verification skill](../../internal/skills/source/skills/clue-verify.md.tmpl) and [acceptance guide](../../guide/acceptance.md).

## What lets work resume

| Decision or observation | Record and next action |
|---|---|
| Work selection and optional proposal pause | The owner's direction selects the milestone or route. Record a requested proposal pause in the tasks. Resume implementation on the owner's instruction. |
| Blocking product question, failed plan assumption, or unaccepted dependency | Record the question and answer in the workspace. Resume the affected work after direction. Record any future-shaping choice in a decision record, and retain an authorized unmerged dependency with the proposal through verification. |
| Durable use case or inferred intent | Record the chosen use case or confirmed intent in the corpus. For a decision record, explicit approval names the approver and venue. Ordinary integration can make a decision binding while its status remains inferred. |
| Human-class proof | Capture who observed what, under which conditions, with result and limits, in the proposal before digest. Resume verification once the proof is available. |
| Blocking review after the configured budget | Report the remaining blockers. A human directive can authorize further passes. A clean pass bound to the current candidate establishes readiness. |
| Missing host enforcement | Record the observed gap and any owner decision to decline or defer. Obtain specific authority before changing host settings. If the owner declines or defers, continue the readiness handoff with the enforcement gap visible. |
| Final acceptance | Local approval identifies the candidate and base. A delegated acceptance record contains the actual approval statement. PR acceptance uses the human-controlled merge. Any change to the candidate requires fresh verification and acceptance. |
| External changes | Obtain the applicable authorization for publication, direct integration, or a coordinated upgrade. Execute the requested operation on the approved target. |

The most important distinction in the first profile preview is between a recommended setting and a proposed policy change. The preview should show whether the recommendation changes the acceptance mechanism, whether allocation would need a remote, and which actions the user can apply independently.

## Challenge

The main assumption is that shared settings can control optional work without silently weakening Cliewen's adopted contract. A narrower alternative is to share only onboarding, writing and documentation options while keeping verification settings specific to each edition. First exercise a new project and a project with an existing acceptance policy, custom review limit and evidence producers. Revise any setting that changes an existing project's admission rules on upgrade or lets a passing report hide missing evidence. Matching every key would still fail maintainers if a profile changed when they must intervene without showing that consequence in its preview.
