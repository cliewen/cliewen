---
id: CAP-009-design
type: design
status: active
links: [CAP-009, CAP-002, CAP-007, ADR-065, ADR-066, ADR-067]
title: Product intent design
---

# Product intent design

## Proposal intent review

`clue intent-review prepare` reads one proposal added between the selected Git base and proposal commit. It includes committed `AGENTS.md` and `docs/vision.md` when present at the base. Repeat `--context` to include relevant plans, decisions or designs from the same base. The packet supplies the review brief, file contents and a result template with a version, both commit IDs and a SHA-256 digest of the input. The reviewer works from this packet in an independent context.

`clue intent-review check` reconstructs the packet from the same arguments and reads one JSON result from standard input. It checks the input binding, structure, status and required finding fields. A structurally valid incomplete report still prints its findings and limitations and exits unsuccessfully. A complete report can contain unresolved findings. The checks establish binding and form. The maintainer assesses the findings and keeps decisions and proposal revisions in change history. The [separate host review decision](../../decisions/IDR-011-bind-intent-review-to-committed-input.md) explains the division of responsibilities.

Pass `--candidate <commit>` to prepare or check a review of the implemented change. The packet names the comparison base, candidate, changed paths and selected governing context. It requires a reviewer with read access to that committed range. The reviewer recovers tracked intent from Git history after the proposal is digested. For direct changes, the maintainer supplies the intended outcome. Because the packet includes the review mode, proposal and candidate results cannot be used interchangeably, even for the same commits. [The final-pass decision](../../decisions/PDR-074-review-implemented-intent-in-the-final-pass.md) places this assessment alongside code and evidence review.

## What the judge checks, and what it refuses to

`corpus.checkIntent` runs beside the other graph rules and is deliberately shallow. It reads the scanner's existing artifact list — `type`, `Path`, `Links`, `Body` — and adds no parsing of its own beyond looking for four literal section headings in a use-case body.

The vision half asserts four things: at most one artifact of type `vision` exists; it sits at `docs/vision.md`; the file at that address, if present, is a vision; and it no longer carries the scaffold bootstrap marker. Nothing about its length, its headings, or its sentences is checked. A vision that says the wrong thing is a well-formed vision, and pretending otherwise would be the most expensive claim this capability could make.

The use-case half asserts placement (`docs/use-cases/UC-<digits>-<slug>.md`, filename prefixed by the identity), that the links name at least one `G-` and at least one `CAP-` identity, and that the body carries `## Actors`, `## Trigger`, `## Main flow`, and `## Outcome`. Link *resolution* is not re-checked here: `checkLinks` already does it for every artifact, and a second rule would report the same defect twice. Nothing anywhere requires a use case to exist, and no rule reads a goal or capability looking for one.

The scaffold bootstrap rule fires only when the file exists, which is what lets a repository with no vision stay green while a repository that ran `clue init` and stopped is told to finish.

## The intent report

`clue validate --intent` derives `corpus.IntentState` and prints it. It is a state report, not a scorecard: the vision line names the identity, status, and whether `provenance` marks the meaning inferred; each use-case line names the identity, status, and the capability identities it crosses, in declaration order. A corpus with no vision prints one line saying so and exits with whatever the validation verdict was — the absence is state, never an issue.

Each goal line names its status, the capabilities whose required `goal:` field names it, and the plans whose `links` name it — every capability and plan shown with its own status, path-ordered. `Intent` builds both reverse lookups once per scan, over the corpus's existing artifacts: `servedBy` from every capability's `goal:` field (an intent-thread edge, required and singular), `deliveredBy` from every plan's `links` (a delivery-thread edge, conventional and possibly plural). Neither traversal follows a second hop — a plan's own capabilities, or a capability's own criteria, are not read — which is what keeps the report bounded the same way CAP-007's directional design keeps `clue context` bounded. A goal named by neither prints `none` for that list (PDR-063).

There is no figure anywhere in the report. It computes no ratio of goals or capabilities with use cases, and no ratio of a goal's own served-or-delivered state, because a percentage over an optional or a durable-want artifact reads as a target and the only way to move it is to write artifacts nobody needs.

## Reaching a use case from a capability

Links point down: a use case names its goal and its capabilities, a goal names the vision, and a capability's links are unchanged. That leaves one direction unserved, and `clue context` serves it without a second edge.

After printing the slice, the command scans the corpus for artifacts of type `use-case` whose `links` contain the root's identity, and prints their identity, title, and repository-relative path, ordered by path. It follows nothing and emits no content, so the slice, its byte count, and its frontier are exactly what they would have been. The scan is by artifact type rather than by link direction in general: a generalized reverse-link mode returns almost nothing for a leaf and most of the corpus for a goal or a vision, which is precisely backwards.

A criterion or milestone identity given to `context` resolves to its owning artifact first, so naming is computed against the artifact the reader actually received.

## Materializing and migrating

`clue init` writes `docs/vision.md` from a template carrying `<!-- clue:vision:bootstrap -->` and an empty `docs/use-cases/README.md` index; both go through `writeIfAbsent`, so a repository that already has either keeps it. The corpus index picks both up through the ordinary regeneration — a sibling `.md` and an artifact-bearing subfolder are shapes `indexTargets` already knows.

`MIG-014` splits along what can be proven. The use-case folder README is structure with no meaning in it, so migration creates it and adds its index row the way `MIG-011` does for the overview folders. The vision is not: nothing in a repository proves why a product exists, so migration emits a notice naming the absence and the workflows that fill it, and never writes the file. The notice blocks nothing — a plan carrying it still applies — which is what keeps an established corpus from going red for an artifact its authors could not have written.
