---
type: index
title: Design
---

# Design

Local acceptance has a separate Git transition flow: candidate preflight, interactive or recorded human approval, repeated preflight, locked base comparison, and a merge preserving the exact candidate tree, with a message built from the change's proposal and its human evidence. The [local acceptance design](../capabilities/CAP-012-local-acceptance/design.md) specifies the local default and explicit PR selection, the record format, refusal, and interruption recovery. Source and adopter repositories share policy selection; this repository selects local on main under PDR-070. The ID allocator is unchanged.

Human reference presentation is separate from raw corpus identity and validation. The [readable-reference design](../capabilities/CAP-013-readable-references/design.md) explains the shared writing instruction, local naming index and explicit diagnostic subjects; none changes proof semantics or claims to measure comprehension.

Before implementing a consequential proposal, a maintainer can request an independent intent review. Cliewen prepares a packet from the committed proposal and governing base context, checks the returned report against that input and leaves proposal decisions with the maintainer. The implemented candidate still goes through final review and acceptance. [Product intent design](../capabilities/CAP-009-product-intent/design.md) defines the review packet and result checks.

The tracked final review compares the committed outcome with the agreed intent in the same pass as correctness and evidence. For direct work the maintainer can request that assessment on any committed comparison range. [The final-pass decision](../decisions/PDR-074-review-implemented-intent-in-the-final-pass.md) covers the review and human decision boundary.

This is Cliewen's cross-cutting behaviour overview. It explains how the agent workflow, deterministic CLI, durable corpus, CI wall, and human acceptance boundary work together. [Architecture](../architecture/README.md) covers their static boundaries; capability designs hold local implementation detail.

Before consequential implementation, `clue planning` can expose the project's optional planning controls, score readiness from supplied inputs and retrieve selected supplemental documents. The agent still consults governing corpus context and waits for a human answer when the proposed behavior requires one. [Focused context design](../capabilities/CAP-007-focused-context/design.md) defines the optional reads.

`clue docs settings` exposes optional writing controls to the tracked workflow. The optional documentation checker has a separate scope and result from the mandatory corpus judge. [Documentation check design](../capabilities/CAP-002-validate/design.md#optional-documentation-checks) describes the report and Mermaid adapter.

Projects can compose execution reports from their test runners against the expected executable scope of a selected commit. The report tells maintainers which declared tests ran and which results need attention. Corpus validation still supplies the verdict on test attribution and manifest freshness. [Execution assessment format](../capabilities/CAP-002-validate/design.md#optional-execution-assessment)

Before relying on a required status check, compare its exact name and app binding with the visible GitHub branch policy. The inspector reports missing requirements and incomplete visibility separately. The maintainer can then check whether the workflow ran the relevant step and whether a failure blocks merging. [Inspect expected status checks](../../guide/ci-wall.md#inspect-expected-status-checks)

```mermaid
sequenceDiagram
    participant U as User
    participant A as Agent
    participant C as clue
    participant D as /docs
    participant H as Human
    U->>A: Request a change
    A->>C: Read context and validate
    A->>D: Update current truth and evidence
    C-->>A: Deterministic corpus result
    A->>H: Present reviewed pull request
    H->>D: Merge accepts the change
```

Intent enters the same loop from a different side. When a repository states no direction, the agent elicits one in conversation (greenfield) or infers a cited draft from repository evidence (brownfield); `clue` reports whether one exists and never interviews or infers, and the human accepts meaning at the merge boundary like everything else ([PDR-055](../decisions/PDR-055-intent-discovery-divides-interview-inference-and-acceptance.md)). Drafted intent stays `draft` with `provenance: inferred` until a human confirms it, which is the corpus's existing way of separating what was concluded from what was agreed. A tracked change's proposal names the vision it proceeds under, or states that the repository has none ([C-023](../constraints/C-023-full-work-discloses-its-vision.md)). `clue next` is the read-only orientation path for the delivery thread: it derives candidates from active plan tables and leaves selection and plan-health judgement with the human and agent.

Executable proof crosses one exchange boundary. The agent establishes repository-owned producers using native metadata, executable-bound custom metadata, or a stable naming fallback. An explicit aggregate command collects every producer and atomically writes `.clue/evidence.yaml`. The judge verifies references and fingerprints from the current checkout; validation, coverage and parity share that model. Export failures leave the previous complete snapshot, which becomes invalid if its inputs changed. [CAP-002 design](../capabilities/CAP-002-validate/design.md) owns the format and failure behavior; [ADR-071](../decisions/ADR-071-framework-neutral-evidence-export.md) records the boundary.

Parallel identity allocation is a separate operational flow. It uses Git as the compare-and-swap transport without making the remote part of corpus judgment ([ADR-068](../decisions/ADR-068-git-serializes-identity-claims.md)).

```mermaid
sequenceDiagram
    participant A as Allocator A
    participant B as Allocator B
    participant R as Git allocator branch
    participant L as Checked-in ledger
    A->>R: Push next claim
    B->>R: Push same-parent claim
    R-->>A: Fast-forward accepted
    R-->>B: Non-fast-forward rejected
    B->>R: Fetch winner and push following claim
    R-->>B: Fast-forward accepted
    A->>L: Append reservation event
    B->>L: Append reservation event
```

Only reservation claims cross the remote boundary. A feature branch's `live` and `retired` events stay in its checked-in ledger, so an abandoned branch cannot make accepted repository state claim that an artifact exists. Independent event lines merge with Git's union driver; loading folds them monotonically and validation rejects contradictory identity metadata.

The feedback loop is deliberate: a change first asks which durable document a reader will need, updates that document only when the system truth changed, then verifies the corpus against the same revision. Decisions explain why a future choice constrains work and link here or to architecture when they affect this view; they do not duplicate it. Diagrams belong here when they make an interaction or flow easier to review than prose.

<!-- clue:index:start -->
<!-- clue:index:end -->
