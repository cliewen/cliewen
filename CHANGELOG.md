---
type: changelog
title: Changelog
---

# Changelog

All notable, user-visible changes to `clue` and the Cliewen skills. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow semver. Each GitHub release body is this file's matching version section, extracted verbatim by the release workflow — a release with no section here fails.

## [Unreleased]

### Added

- Use `clue ci inspect` to compare expected GitHub status checks with the requirements visible for a branch. The read-only report distinguishes missing checks from incomplete policy information and shows ruleset bypass visibility.
- Use `clue evidence assess` to compare test runner reports with the expected tests committed for a Git revision. The report identifies missing runners, stale reports, and individual tests whose results need attention.
- Run `clue docs check` for optional Markdown link and metadata checks, and enable Mermaid syntax checks with an explicitly installed parser. Use `clue docs settings` to inspect writing, documentation and release note options.
- Inspect planning settings with `clue planning`. Consequential changes can use advisory readiness scores, bounded supplemental context and an opt-in read of existing project guidance. Set the options in `.clue/config.yaml`.

### Changed

- Review any committed change by passing `--candidate` to `clue intent-review prepare` and `clue intent-review check`. The tracked final review now compares the delivered outcome and scope with the agreed intent in the same pass as correctness and evidence.

### Added

- Use `clue intent-review` before implementing a proposal with unresolved questions about direction or scope. The command prepares committed context for an independent reviewer and checks the returned report against the same revisions and context.

## [0.34.0] - 2026-12-07

### Added

- Preview Solo and Team setup recommendations with `clue profile`. Pass `--apply` to save the selected profile. Acceptance and identity allocation continue to use their existing settings.

### Migration

- After upgrading the binary, preview `clue migrate`, then run `clue migrate --apply` to refresh the installed skills and CI workflow.

## [0.33.1] - 2026-11-20

### Fixed

- `clue id next` no longer hands out a criterion number that is already declared in a criteria file still at `status: draft`. The identity ledger now covers criteria in draft criteria files too, and `clue validate` reports such a criterion when the ledger does not carry it.

### Migration

- After upgrading, preview `clue migrate` and apply it: it adds every declared criterion the ledger does not carry yet, raises each prefix's counter above the numbers in use, and marks as live a reservation the allocator handed out for a number that was already declared. If the same run also has to rewrite the ledger for another reason, the criteria are added on the next run, so run `clue migrate` again until it plans no change. Until then `clue validate` reports each criterion missing from the ledger.

## [0.33.0] - 2026-11-09

### Changed

- Tracked changes no longer have an acceptance brief. You accept a change by deciding on the exact candidate, and the agent tells you in a few plain sentences what changed, what was checked and what is still uncertain.
- `clue accept <candidate-sha> --base <base-sha>` takes no `--brief`. It finds the change from the one proposal the candidate adds after the base and writes the merge message from the change's title and the proposal's human evidence. Passing `--brief` stops with a message saying the brief is no longer used.
- A recorded approval names the candidate and base only. A record that still has a `brief-sha256` line is refused with the same message.
- Proof for a `Test-type: Human` criterion now goes in a `## Human evidence` section of the change proposal: who observed it, under which conditions, what they saw, the result, and what was not observed. Local acceptance copies it into the merge message.
- The shipped validation workflow no longer reads the pull request body, and the tracked pull request form has no acceptance brief section.

### Migration

- After upgrading, preview `clue migrate` and apply the reviewed managed-instruction update.
- Delete `.clue/acceptance/brief.md`; `clue init` no longer creates it.
- Remove the `brief-sha256` line from `.clue/acceptance/approval.yaml`, or delete the file and run `clue init` to recreate it.
- If your repository copied the tracked pull request form into `.github/PULL_REQUEST_TEMPLATE/tracked.md` or `.github/pull_request_template.md`, remove its acceptance brief section.
- Remove wording in your own repository instructions that asks for an acceptance brief.

## [0.32.0] - 2026-10-20

### Changed

- The skills now ask the agent to write status reports, summaries of what was done and handoffs in everyday words: what happened, what you need to do and what comes next. A file path, a command or an internal identifier appears only when you ask for it or need it to act, and is explained in a few words. Identifiers beside names in documents are unchanged.
- The change-loop skill now says, before it branches, whether it will push the work or open a pull request, and under local acceptance it does neither unless you ask. It keeps the work on a local branch. Under pull-request acceptance the loop pushes and opens the draft pull request as before. Asking for a push is not asking for a pull request.
- The default pull request template `clue init` installs is now a short description for contributors (what changes, why, how it was checked) instead of the maintainer checklist. The full tracked-change form, with the acceptance brief and review checklist, moves to `.github/PULL_REQUEST_TEMPLATE/tracked.md`, and the change-loop skill opens a tracked pull request from it. A repository that already has a template keeps it; `clue init` does not replace it.
- Validator messages for a new change workspace now say what to write: how a proposal declares itself plan-less, and the id each tasks and open-questions file takes. The change-loop skill states the same.
- `clue id next --dry-run <prefix>` prints the next identity without reserving it, and leaves the ledger unchanged. A flag written after the prefix is now rejected instead of being read as the repository path.
- To refresh only a repository's README indexes, the change-loop skill and `clue help` now point to `clue scaffold`. `clue init` also recreates any acceptance policy, vision bootstrap or evidence template you deliberately removed, so it is the wrong command for an index refresh.

### Migration

- After upgrading, preview `clue migrate` and apply the reviewed managed-instruction update. Align custom repository instructions with the same everyday-words writing method for reports and handoffs.

## [0.31.0] - 2026-10-10

### Changed

- Approve an exact reviewed candidate in your conversation and let the agent execute local integration with a recorded approval. `clue accept --approval <file>` binds the decision to the candidate, base and complete brief hash, retains the actual approval and repeats all freshness checks. Explicitly authorize the push if you want that delegated too.
- Local acceptance now supports safe internal Git links, including skill mirrors, using committed target content rather than live filesystem targets. Unsafe links and submodules remain refused.

- Human CLI reports identify goals, capabilities, criteria and milestones by readable names with secondary IDs. Diagnostics name explicitly local subjects without confusing them with Cliewen's internal rules; validation results and machine-facing identities are unchanged.
- Agent instructions and acceptance templates explain referenced meaning in the current text and use descriptive links for optional detail. Release notes describe user-visible changes and upgrade actions without internal rule codes.

### Migration

- After upgrading, preview `clue migrate` and apply the reviewed managed-instruction update. Align custom repository instructions with the same writing method. Run `clue init` to add the approval-record template without overwriting existing files. No new corpus schema or identity migration is required.

## [0.30.0] - 2026-10-09

### Changed

- You can accept changes locally without a pull request. Local acceptance on `main` is now the default, including in existing repositories without an acceptance policy. The agent prepares the change and its evidence; you review the acceptance brief and confirm with `clue accept`.
- Choose a pull-request workflow with `clue init --acceptance=pr`. Existing explicit choices are preserved, and init refuses to overwrite a different choice.
- The [acceptance guide](https://cliewen.dev/acceptance) explains both workflows. Update bookmarks to the former `/local-acceptance` page.

### Migration

- If your repository requires pull requests, record `mode: pr` and your integration branch in `.clue/acceptance.yaml` before upgrading. Without that file, acceptance now defaults to local on `main`.
- Upgrade `clue` and its agent instructions together. Preview `clue migrate`, then apply the reviewed update. Custom repository instructions are preserved; update any wording that still requires pull requests by default. ID allocation and coordination work as before.

## [0.29.0] - 2026-10-09

### Local acceptance

- Adopters may explicitly select local human acceptance with `clue accept`: preflight an exact candidate, confirm it interactively, and preserve its tree, proposal history and complete acceptance brief in a local merge commit. PR acceptance remains the default; the ID ledger and allocation coordination are unchanged. Generated lifecycle skills and the new `.clue/acceptance/brief.md` template carry the local handoff and its procedural trust limits.

### Changed

- **The generated `clue-delta` change loop no longer stops at the local-allocation warning when the agent is the only contributor.** On the warning from `clue id next CH`, the agent now reads the remote with `git ls-remote --heads origin` for any other `ch-*` branch, merged or not, and for a `clue/id-allocator` branch, whose existence is enough because the listing shows no claims. With none, it continues on serialized allocation and states in the acceptance brief that allocation was local, what it read, and that `clue id coordinate` comes before a second contributor. It stops where another change branch or the allocator branch exists or the remote cannot be read, and enabling `clue id coordinate` ends that question. A clone that has not pushed is invisible to the check, which the skill says.

### Migration

- Upgrade the binary and matching CI caller to v0.29.0, then preview `clue migrate` and apply the reviewed managed-skill update. No new mandatory corpus schema migration is introduced. Run `clue init` to add the missing `.clue/acceptance/brief.md` template without overwriting existing files. PR acceptance remains the default; local acceptance requires an explicit repository decision and `.clue/acceptance.yaml` on the accepted base before using it. ID allocation and coordination keep their existing requirements.

## [0.28.0] - 2026-10-04

### Changed

- **Each generated skill now names itself and says when to use it.** The entry point's frontmatter carries `name`, equal to the skill's directory, and a `description` that states what the skill does and when to reach for it. Agent hosts that list skills by description, such as Claude Code, previously showed the generated-file comment for all six `clue-*` skills. The refreshed skills arrive through `clue migrate` as part of the usual managed-skill update.
- **Markdown files now open with frontmatter by default.** A file that is not a corpus artifact carries a two-field header, `type` and `title`, with no ID, so it never enters the identity ledger. `clue init` and `clue scaffold` write every Markdown file this way except the pull-request template, which your forge pastes into every new pull request. The generated skills, including every reference file, now carry `type` and `title` too.
- **`clue validate` requires those headers on the corpus and on Cliewen's delivered files.** Every Markdown file under `docs/` and `changes/` needs frontmatter. A folder README is a typed document, not an artifact: it declares `type: index` and a `title` and owes no ID. `AGENTS.md`, `CLAUDE.md`, the `.clue/evidence/` guides, `.github/cliewen-wall.md`, and every file of a Cliewen skill need a `type` and `title` when present. Your other Markdown is never checked.
- **`clue scaffold` adds the `type: index` header to a top-level folder README that has none**, titled from its first heading, and keeps an existing header when it regenerates the index. It still writes no other file.
- **`clue migrate` adds the header to every README under `docs/` or `changes/` that lacks one (`MIG-019`), at any depth, and reports the files you own that lack one (`MIG-020`).** The notice names the hub, Claude entry point, evidence guide, or wall checklist and the `type` it needs; migration never edits those files.
- **The two change routes are now called `direct` and `tracked` instead of `simple` and `full`.** What each route requires is unchanged. One question decides between them: does the work change the accepted contract? Direct, the default, is for work that keeps every promise; tracked is for work that changes one and runs the proposal, evidence, digest, and human-merge loop. The generated skills, the `AGENTS.md` and pull-request template that `clue init` and `clue scaffold` write, and `clue` messages use the new names, so an agent now says `Recommended route: direct` or `Recommended route: tracked`.
- **The Cliewen validation workflow accepts a route override in either spelling, permanently.** A commit carrying `Cliewen-Route: direct` and `Cliewen-Recommendation: tracked`, or the older `simple` and `full`, or a mix of the two, counts as a complete override, so commits written under earlier skills keep passing. Any other value still leaves the acceptance-brief check in force.
- **`clue migrate` reports a routing hub that still uses the old route names.** When `AGENTS.md` still says `Recommended route: simple` or `full`, or shows the old trailer values, the migration plan adds a notice naming the new ones. It never rewrites your hub.

### Migration

- Run `clue migrate` on the upgrade branch: applying it gives every README under `docs/` or `changes/` its `type: index` header, and the generated skills arrive with theirs. For each `MIG-020` notice, add a header such as `type: agent-hub` and the file's title to the top of that file yourself; the upgrade is not complete while a notice remains. `clue validate` reports any delivered file still without one.
- Old override trailers keep passing, and nothing is rewritten for you. If `clue migrate` reports `MIG-018`, update your `AGENTS.md` route sentence and override example to `direct` and `tracked` on the upgrade branch; the upgrade is not complete while that notice remains, because an agent reading the old hub would otherwise mix the two vocabularies.

## [0.27.0] - 2026-09-30

### Added

- **`clue validate --intent` now states which capabilities and plans currently serve each goal.** Every goal's line names the capabilities whose `goal:` field names it and the plans whose `links` name it, each with its own status, so a goal like "the product is public" — served by a completed plan and no standing capability — is no longer indistinguishable from a goal nothing has touched yet. No new goal status and no coverage ratio: a goal named by neither prints "none" for that list, and the report computes no percentage or count, matching the existing rule for use cases.

### Changed

- Executable evidence now uses one versioned `.clue/evidence.yaml` manifest for every language and test framework. Repository-owned producers export native tags, custom executable metadata or stable naming fallbacks; `clue validate`, coverage and parity check the same classified references and complete input fingerprints without running producers or tests. The built-in Go/JVM/Cucumber harvesters leave the judge; existing adopters must establish export before upgrading. `clue migrate` reports that obligation without fabricating proof. Generated lifecycle skills and `clue init` now provide the export workflow, multi-producer aggregation and framework examples.

### Migration

- Existing adopters must establish a repository-owned export to `.clue/evidence.yaml` before relying on upgraded validation; the judge no longer scans test frameworks directly. On an upgrade branch, pin the binary and CI caller to `v0.27.0`, run `clue migrate` without `--apply` to inspect the managed-carrier updates and evidence-export notice, and use `clue init` to materialize missing `.clue/evidence/` examples without overwriting existing files. Adapt and test producers for every actual suite, aggregate them into one manifest, and commit the export with its source inputs. Prefer native executable metadata, then custom annotations/attributes/decorators, then stable naming fallbacks; migrate proximity comments and split multi-AC executables without relabeling automated proof as Human or draft. Apply the reviewed migration with `clue migrate --apply`, run the repository's tests and `clue validate`, and retain the normal review and CI gates. Exporters establish discovery and attribution; the judge checks references and freshness without invoking them.

## [0.26.0] - 2026-09-13

### Added

- **The agent now finds out whether your merge boundary is actually enforced, and tells you when it is not.** Branch protection is a setting at your Git host, so nothing in your repository records it and `clue validate` can never see it — a repository could run Cliewen for years with a green validate and no enforcement at all. Before an agent marks a pull request ready for the first time, the generated skills now have it ask the host what the branch enforces. When force-push and deletion are not blocked, the validation check is not required, pull requests are not required, or the bypass list is not empty, it stops, says plainly what is missing, and offers the exact commands your host accepts. It applies nothing without your explicit go-ahead, and on a host it cannot query it reports the state as unknown rather than assuming you are covered. If you decline, the pull request still goes ready and the handoff records that the boundary is unenforced along with your reason.
- **The Cliewen validation workflow now tells you on every run whether GitHub actually blocks merging on the branch it checks.** The `validate` job adds a notice when the branch blocks deletion and force pushes, requires pull requests merged only by merge commit with conversations resolved, and requires the `validate` check, and a warning naming each missing rule when it does not. If GitHub cannot be asked, the warning says the state is unknown. The report never changes the job's result. The workflow's token cannot read classic branch protection or a ruleset's bypass list, so the notice says the bypass list went unseen, the warning says classic branch protection went unseen, and both are left for you to check. You get this by updating your caller's workflow reference.
- **`clue init` writes `.github/cliewen-wall.md`, a short checklist of the branch settings that make the `validate` check block merges**, and the generated `.github/workflows/clue.yml` points to it. The checklist is yours to edit; `clue migrate` does not add it to existing repositories, where the workflow's warning links to the same guidance.
- **The generated `clue-plan` and `clue-delta` skills now ask you to challenge a consequential commitment before it is made.** Before adopting or revising a plan's promise, or writing the proposal for a change to what adopters receive, the guidance names the assumption most likely to undermine the work, a credible alternative, the cheapest useful test, and the result that would stop or revise it — proportional to consequence, so simple or already-understood work proceeds without ceremony.
- **The generated `clue-delta`, `clue-extract`, `clue-upgrade`, and `clue-verify` skills now tell you where a reusable mid-change discovery belongs.** Past an eligibility bar — it cost something to find, and a fresh agent doing the same task would plausibly hit it again — the guidance files it into a capability's own `design.md`, or your repository's own contributor or operational guidance when it is not tied to one capability, scoped to what was actually observed.

### Migration

- **No repository migration is required for this release.** `clue migrate` recognizes this release's generated carriers as a managed baseline; there is nothing else to apply.

## [0.25.0] - 2026-09-11

### Changed

- **Cliewen now checks whether a milestone plan still holds before work resumes.** The generated planning and change-loop skills ask an agent to reassess a plan when it starts or resumes milestone work, and when new evidence challenges the campaign. A passing check adds no paperwork. If the plan no longer holds, affected work pauses for human direction and the selected revision is declared before work continues. Routine replanning no longer needs a decision record; a record is reserved for the selected course when it will constrain future work.
- **`clue next` makes unfinished campaign work visible.** The read-only command prioritizes `doing` and then `todo` milestones in active plans, lists alternatives with `--all`, and explains unfinished rows in draft plans instead of reporting no task. Inferred non-decisions keep `reversal-cost: low|high` only until human verification; migration removes the field from verified artifacts, and validation rejects the inert form.
- **`clue migrate`'s one-time ledger backfill now seeds the milestone `M` counter, too.** A milestone is a table row inside a plan, not a frontmatter-bearing artifact, so the backfill previously left `M` unseeded and `clue id next M` would allocate a colliding `M-001` in a repository whose plans already declare `M-xxx` identities. The backfill now marks every declared milestone live or retired by its own status, the same way it already does for acceptance criteria, so the counter starts above every milestone any plan declares.
- **A repository whose ledger already existed before milestone identities were covered now gets them, too.** The one-time backfill above never runs again once a repository has a ledger, so a repository that adopted the ledger earlier than that change kept an unseeded `M` counter forever. `clue migrate` now also seeds any milestone identity missing from an already-existing ledger, live or retired by its own status, leaving every other identity untouched — so `clue id next M` allocates safely above every declared milestone there too, including under Git-coordinated allocation.
- **`clue validate` now catches a colliding milestone ID, the same way it already catches a colliding native-prefix ID.** The same `M-xxx` declared in a milestone table row in two different plans fails loudly and names both plans, and once a repository has a ledger, an `M-xxx` whose ledger state disagrees with its declaring row's own status (a live milestone the ledger marks retired, or the reverse) fails and names the mismatch. A milestone with no such conflict, and a repository without a ledger yet, are unaffected.

### Migration

- **`MIG-016` seeds milestone identities missing from an existing identity ledger.** Run `clue migrate` to preview the complete plan before applying it; live and retired milestones are recorded without renumbering existing identities. Repositories upgrading from the previous release may also have verified non-decision artifacts cleaned of obsolete `reversal-cost` metadata by the same migration preview.

## [0.24.1] - 2026-09-09

### Changed

- **Installed Cliewen skills are more direct to use without relaxing workflow safeguards.** The upgrade workflow groups release and migration-preview outcomes in a quick decision table, and the agentic-review workflow separates reviewer responsibilities into scannable bullets while retaining its protected severity and hosted-review boundaries. The standalone skill directories also remove a duplicated pull-request rule and an historical MADR case study that an adopter does not need to perform a conversion.

### Migration

- **No repository migration is required for this patch release.** `clue migrate` recognizes this release's generated skill files as a managed baseline; there is nothing else to apply.

## [0.24.0] - 2026-09-08

### Added

- **Teams can allocate Cliewen identities safely from concurrent clones and worktrees.** A maintainer enables a repository once with `clue id coordinate`; after that, `clue id next` serializes single or batch reservations through a permanent Git remote branch, and `clue id sync` imports assigned reservations without write access. The checked-in ledger is now an append-only event log with Git's built-in union merge rule, so lifecycle updates from separate branches combine without a custom merge driver. Local-only allocation remains available but warns that it is not safe for parallel contributors. Migration converts existing ledgers without changing their effective identities and installs the merge rule for adopters; `clue init` installs it too, appending it to an existing `.gitattributes` rather than leaving a repository that already has one without a merge driver, and the rule is recognized however a repository writes it rather than as one exact line. Which remote a repository allocates through is now recorded in `.clue/id-coordination.yaml` beside the ledger rather than inside it, so commit both after `clue id coordinate`. The ledger is merged with Git's union driver, which keeps both sides of every difference — right for a list of events, wrong for a setting. Kept apart, two branches that each enabled coordination against a different remote produce an ordinary merge conflict that Git raises for you to resolve, instead of a repository that reaches the integration branch claiming two remotes and stops every command until someone edits it by hand. Pointing an already-coordinated repository at a different remote is likewise refused unless you pass `--force`, because it abandons the claims recorded on the remote you leave. Ledgers already carrying the setting inline keep working and move it out when next saved. A settings file that exists but names no mode is a new failure: wherever a ledger exists to read it, every command that loads it stops and says so, rather than reading it as local allocation and quietly handing out numbers a coordinated team has already taken. `clue migrate` is the one exception and does not stop — it prints a notice naming the ledger it could not read, and carries on with the rest of its work. No command repairs that file: delete it to allocate locally, or give it a `mode`. If the ledger itself ever comes back doubled, nothing is lost: every identity survives, `clue id repair` writes it back clean, `clue migrate` offers the same repair, and any command that saves the ledger repairs it in passing.

### Migration

- **`MIG-015` converts existing identity ledgers to the append-only, union-merge format without changing their effective identities.** Run `clue migrate` to preview the complete plan before applying it; the migration also installs the union merge rule in `.gitattributes`. Repositories using Git coordination keep their remote setting in `.clue/id-coordination.yaml`, which should be committed alongside the converted ledger.

## [0.23.0] - 2026-09-07

### Added

- **A corpus can say what the product is for.** `docs/vision.md` (identity `VIS-001`) holds one concise statement per repository: what this is, whom it serves, what is in scope, what is deliberately out, what success would look like, and what is still uncertain. Goals link up to it. It is not a roadmap or a requirements list, needs no business case, and is edited when the direction changes rather than when a feature ships. `clue init` writes a marked bootstrap into a new repository, which `clue validate` rejects until you replace it, the same treatment the architecture and design overviews already get.

  **Having one is optional.** A repository with no vision stays valid, no work is blocked for lacking one, and `clue migrate` will not write one for you: nothing in a repository proves why a product exists, so a tool that drafted one would be inventing the single artifact with no evidence base. What you get instead is a `MIG-014` notice that blocks nothing.

- **Optional use cases, for the journey a capability cannot hold.** `docs/use-cases/UC-xxx-<slug>.md` describes one actor's path end to end across several capabilities: actors, trigger, main flow, outcome, plus preconditions, alternative flows, and open questions when they carry meaning. Write one when ordering or failure recovery carries meaning, when several actors collaborate, or when criteria that are each locally correct still do not add up to the outcome. Do not write one when a capability and its criteria already describe the behaviour, when there is no real actor interaction, or when it would restate a goal.

  **Zero use cases is a normal number.** `clue validate` never requires a goal, capability, or criterion to have one, and no report prints a coverage figure over them: a percentage over an optional artifact reads as a target, and the only way to move it is to write journeys nobody needed.

- **`clue validate --intent` reports what your corpus states.** The vision, its status, and whether an agent inferred its meaning or a human wrote it; then each use case with the capabilities it crosses. A missing vision is reported as a state and exits 0. No ratios.

- **`clue context` names the use cases that reach an artifact.** Intent links point down the composition: a use case names the goal it serves and every capability it crosses, and nothing names it back, so no edge has to be kept in step in two files. For the direction the links do not run in, `clue context <id>` lists the use cases whose links name that artifact, by identity, title, and path. It follows nothing and adds no content, so your slice and its bound are unchanged.

- **Agents elicit intent on a new repository and infer it on an existing one.** The generated `clue-plan`, `clue-delta`, and `clue-extract` skills now carry the intent model and its discovery workflows. On a greenfield repository the agent runs a short adaptive interview in your own vocabulary, asks only questions whose answers would change what it writes, and summarizes for your correction before treating anything as agreed. On a brownfield repository it reads documentation, code, tests, CLI help, configuration, deployment definitions, and existing decision records first, cites the sources behind material claims, separates what it observed from what it concluded, and records contradictions rather than resolving them. Strategic intent is never derived from implementation structure: code shows what a system does and cannot show why anyone wanted it. Drafted content stays `draft` with `provenance: inferred` until a human confirms it, and that stays true when you explicitly ask for a draft from very little.

### Changed

- **The acceptance brief names the vision a full change proceeds under.** The pull-request template gains one required line: the active vision this change serves, or a statement that the repository has none and the change proceeds without one. The shipped validation workflow already fails a non-draft pull request that leaves a `REQUIRED` placeholder, so the disclosure does not depend on anyone remembering it. Simple work has no brief and makes no such statement.

- **`clue init` materializes `docs/vision.md` and an empty `docs/use-cases/`.** Both are added to the corpus index. The use-case folder is expected to stay empty in most repositories.

### Migration

- **`MIG-014` adds the optional use-case folder and reports a missing vision.** `clue migrate` creates `docs/use-cases/README.md` and its corpus-index row, which is structure with nothing asserted in it, and emits a non-blocking notice when the repository states no vision. It never writes vision content. A repository that already has either is left alone, and a repository that deliberately states no direction can simply keep not stating one; the acceptance-brief line above is where that choice becomes visible.

- **The corpus-index line now names every migration that contributed a row.** `docs/README.md` is written once per plan, so when `MIG-011` and `MIG-014` both create folders in the same run — the usual case the first time an existing repository migrates — the single reported change used to be credited to `MIG-011` alone, and the folder `MIG-014` created appeared to be someone else's work. That line now spells out which folders came from which migration. A plan where only one migration creates folders reads exactly as it did before.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.24.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.24.0 binary rejects older Cliewen skill versions as drift. Upgrading an existing repository: run `clue migrate` to preview the corpus changes and the new `MIG-014` notice, then apply the offered structural updates. Migration creates the optional use-case folder but never invents a repository vision; a missing vision remains valid and non-blocking. Nothing is deleted for you.

## [0.22.0] - 2026-09-03

### Migration

- **Declare what kind of repository yours is.** `clue migrate` now reports `MIG-012` when a repository has never said whether it adopted Cliewen or is Cliewen's own source repository. Add `.clue/role.yaml` containing `role: adopter` — that is the answer for every repository that adopted Cliewen. The notice is non-blocking and nothing else waits on it: a repository without the marker is treated as an adopter, and no check fails for its absence. `clue init` writes the marker for a new repository and never overwrites an existing one.

  **A marker that is present but unreadable is a new `clue validate` failure.** An unknown role, an empty role, or malformed YAML is reported rather than quietly treated as an adopter — the role is the only switch on the adopter-carrier check below, and a one-character typo silently disabling a validator rule is the drift the marker exists to end. Fix the file's contents, or delete it to go back to being an undeclared adopter. A *missing* marker still fails nothing. The `MIG-012` notice above tracks only whether the file is there; what is inside it is validation's business, so a typo shows up as a red `clue validate` rather than as a migration notice. Migration deliberately does not write it for you, because it cannot tell the two kinds of repository apart, which is the ambiguity the marker exists to end.

### Added

- **An analysis can say where its findings ended up, so a spent spike can leave.** A spike is a measurement pinned to the revision it observed, not permanent truth, but until now nothing said when one had done its work — so findings accumulated in every corpus forever. An analysis may now carry `carried-by: [ID, …]` naming the durable artifacts its findings reached: an architecture or design overview, a decision, a capability. Once every plan that analysis serves is complete, `clue migrate` reports it as `MIG-013` with the evidence behind the claim. Both conditions are required, and the declaration is the half no tool can infer — a completed campaign says the campaign ended, not that its findings survived anywhere, so plan completion alone would sweep up every spike you have at once.

  **A spike that a live decision or constraint still cites is never reported, whatever its plans and carriers say.** A decision record is compact on purpose: it states what was decided, and the material that makes the reasoning checkable lives in the spike it came out of. Delete that and the rule is still readable but no longer reviewable. In a corpus where decisions routinely cite the spikes they came from, this leaves most of your analysis in place, which is the intended result — the population that can leave without cost is the transient register. A `links` entry is how a Cliewen record cites, so where a decision's link to a spike records provenance rather than evidence, remove the citation from the live decision in a reviewed change and the spike is reported on the next preview. That keeps pruning possible and keeps it an explicit human act.

  The report is a candidate and never a verdict. **No command deletes a document.** Migration writes nothing for a reported analysis and refuses nothing because of one; retiring an approved spike deletes its file in a reviewed change, naming it in a successor's `supersedes:`, with Git history as the archive. The `clue-upgrade` skill walks the reported list one document at a time and asks before anything goes. Do not empty a document instead of deleting it: that keeps its index row, its link targets, and the reader's navigation cost while removing the only part with value. The field is optional and its absence is never an error, so a corpus that was green yesterday stays green.

- **A decision or constraint can say whose behaviour it binds, with `binds: adopter` or `binds: repo`.** The field is optional and its absence is never an error. Where it appears, `clue validate` checks its shape in every repository: it is accepted only on a decision or a constraint, and its value must be `adopter` or `repo`. The check that gives the field its point runs only in Cliewen's own source repository, where a record declaring `binds: adopter` must cite a carrier on the surface adopters actually receive — a path under `internal/skills/source/` or `internal/scaffold/templates/`. That is what stops a rule being written into Cliewen's own corpus, bound on adopters, and never shipped to one. Your repository ships nothing, so the carrier check never judges it.

- **`clue validate` keeps a `carried-by:` claim honest.** The field belongs to analysis, must name at least one artifact, and must name something that resolves and is not itself another spike — a spike carrying another spike's findings is a forwarding address, not durability. Validation gains no expiry rule of its own: an unexpired analysis is not an invalid corpus.

### Changed

- **The lifecycle skills now read your repository's role before applying a rule that differs by repository kind.** Cliewen's own repository and an adopter's carry the same corpus shape, and rules about releases, generated skills, and the shipped surface exist only in the former. The generated skills now direct an agent to `.clue/role.yaml` rather than inferring the answer from a directory listing, and never to apply a source-repository rule to an adopter's work. The marker records the role and nothing else — your Cliewen version is already carried by the managed skills' `version:` stamp and your CI caller's `clue-version` input, and a third copy would only drift.

### Fixed

- **A generated index row's status badge now follows the artifact it names.** `clue scaffold` built a row only for an artifact your index did not already reference, and kept an existing row exactly as it stood. That is right for the sentence describing the artifact — you write that, and regeneration must never overwrite it — but the badge beside it was a copy of a frontmatter field made once and never checked again. Change an artifact's status and its row kept the old value indefinitely; nothing reported the disagreement, and running the regenerator changed nothing, which is what made a stale row convincing rather than merely wrong.

  Regeneration now refreshes that badge and leaves the rest of the row alone. Three cases are deliberately untouched: a row you left without a badge gains none, a row linking several artifacts is left alone because no single artifact owns its badge, and a row whose artifact has unreadable frontmatter keeps what it had. A constraint's badge still shows its enforcement rather than its status, so a corpus with enforcement badges is not rewritten into nonsense. **Expect one larger-than-usual regeneration the first time you run `clue scaffold` after upgrading** — that is the accumulated drift being repaired, not new churn.

- **A completed plan may now keep a link to a retired artifact, which is what makes retirement possible at all.** Three rules contradicted each other the moment you tried to retire something a finished campaign linked: retirement is a deletion, `clue validate` rejected the surviving link and demanded a repoint, and a completed plan is frozen — the repair failed the freeze while skipping it failed the judge. Because a campaign's plan naturally links the spikes that fed it, every one of those spikes became permanently unretirable the moment that campaign closed.

  A finished campaign records what it referenced while it ran; its links are history, not navigation a reader follows, so a frozen document is no longer asked to keep a pointer current. The allowance is deliberately narrow: `completed` plans only, and only for an artifact some live record names in its `supersedes:` field. An **active** plan still repoints, and a link to an ID no artifact ever declared still fails everywhere, because that is a typo rather than history. Nothing about the freeze on completed plans changed. One cost is accepted and worth knowing: a frozen plan's *prose* may still contain a Markdown link to a deleted file, which no check covers and the freeze forbids repairing — the sentence stays true and Git history holds the target, but following the link will not work.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.22.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.22.0 binary rejects older Cliewen skill versions as drift. Upgrading an existing repository: run `clue migrate` to preview the corpus and carrier upgrade, or run the `clue-upgrade` skill to be walked through the whole thing, and read the notices — this release adds one asking your repository to declare what kind of repository it is, and one that lists spikes whose findings have been carried elsewhere and may now leave. Nothing is deleted for you. Expect one larger-than-usual `clue scaffold` run afterwards, which is accumulated index-badge drift being repaired.

## [0.21.0] - 2026-08-30

### Migration

- **System architecture and design overviews are now mandatory.** `clue init` and `clue migrate` add marked templates at `docs/architecture/README.md` and `docs/design/README.md`; replace each marker with concise, repository-specific truth before `clue validate` can pass. Migration does not overwrite prose that already exists, indexes the folders it creates so an applied plan leaves no index drift behind, and the lifecycle skills direct an agent to ask before moving an existing overview from another location.

### Changed

- **Cliewen now keeps system documentation living and reviewable.** The generated lifecycle skills require a documentation-impact assessment for every change, keep architecture structure separate from cross-cutting design, retain capability-local design documents, and use Mermaid when a diagram makes the change easier to understand. Decisions now point readers to the relevant overview instead of duplicating it.

## [0.20.0] - 2026-08-29

### Migration

- **No repository migration is required for this minor release.** `clue migrate` recognizes this release's generated carriers as a managed baseline; there is nothing else to act on.

### Changed

- **The upgrade skill now separates release freshness from local carrier currency.** After `clue latest`, it previews `clue migrate` even when the installed CLI is the newest or the release list is unavailable. A clean preview proves that local carriers match the installed binary, but only a reachable release check with no newer version permits the repository to be called fully current; nothing is applied before human authorization. A repository that keeps its own validation job beside the thin caller emits the non-blocking `MIG-009` competing-wall notice on every preview, and that notice alone no longer counts as drift, so such a repository still gets an honest offline report instead of being asked to upgrade with nothing to upgrade to.
- **New repositories tell coding agents how to write accessible guide content.** The generated agent instructions require the Humanizer skill for `/guide` prose when it is available, ask for it to be installed when it is not, and tell agents to introduce technical terms or link to a short glossary definition.

## [0.19.0] - 2026-08-18

### Migration

- **Repositories with `docs/decisions/log.md` need a reviewed full change before upgrading.** `clue migrate` now reports every legacy row as `MIG-010` and blocks all writes; classify each future-shaping choice by subject into an ADR, PDR, or IDR, explicitly account for routine narrative, repair references, and remove the log. Migration never guesses those semantic dispositions.

### Changed

- **Decision records are concise and route by subject.** ADRs hold software and corpus architecture, PDRs hold project/process and methodology, and new IDRs hold implementation choices. Only future-shaping choices earn records; routine facts and chronology stay in their natural carriers. Fresh `clue init` corpora contain no decision log, `clue validate` rejects legacy logs and unsupported decision identities or filenames, extraction inventories legacy rows before deletion, and every generated lifecycle skill carries the same compact record shape.

## [0.18.0] - 2026-08-17

### Migration

- **No repository migration is required for this minor release.** `clue migrate` recognizes this release's generated carriers as a managed baseline; there is nothing else to act on.

### Changed

- **Upgrading Cliewen is now simple work, and the `clue-upgrade` skill says so.** The skill sent the agent to the generic routing text to decide the upgrade's route, which reads a rewrite of the managed skills, the CI caller, and corpus shape as a methodology change and answers "full loop" — so a version move cost a change identity, a workspace, a digest, and an acceptance brief. It no longer does: a release's contract changes are argued and accepted before it is published, so adopting one leaves your repository's own accepted contract unchanged. Run the checks its changed surfaces need and integrate it the way you integrate anything else. One thing still escalates, and it is the one worth escalating: a decision of your own that the release forces on you — an obligation you must choose how to meet, or a reconciliation that changes what your criteria or your CI wall promise — is a full change on its own terms, while the version move around it stays simple. The human authorization before any repository write and the human merge boundary are unchanged. A hub written by a fresh `clue init` states the route on its upgrade row too; your existing `AGENTS.md` is yours and is never rewritten, so the skill is what carries this to a repository already onboarded.

## [0.17.0] - 2026-08-16

### Migration

- **If your repository predates the thin CI caller, `clue migrate` now materializes it instead of telling you to run `clue init`.** Run `clue migrate` to preview the addition at the template's default runner, clue-source, and install-directory choices; a caller that already exists is untouched apart from the reference and version updates migration already performed, and one whose content cannot be safely recognized still blocks. If the preview also reports `MIG-009`, your own workflows still run a pre-caller job that installs and runs `clue validate` alongside the new caller, judging the same pull request under different rules — the older job fails work the caller was configured to treat leniently. `MIG-009` names the workflow file and job so you can remove or reconcile it; migration never rewrites a workflow it did not write.

### Changed

- **`clue migrate` now creates a missing `.github/workflows/clue.yml` instead of telling you to run `clue init`.** The thin caller first shipped in v0.10.0, so a repository adopted before that has none for a reason unrelated to its CI policy, and `clue init` was a poor route to it — safe, because it never overwrites, but it also materializes corpus stubs an established repository may deliberately not carry. The caller is now planned like any other migration write, at the template's default runner, clue-source, and install-directory choices, and previewed before it is applied. A caller that already exists is untouched apart from the reference and version updates migration already performed, and one whose content cannot be safely recognized still blocks.

- **`clue migrate` now reports a job in your own workflows that validates beside the caller.** After the caller arrives, a pre-caller job that installs and runs `clue validate` keeps running, and the two walls judge the same pull request under different rules — the older one fails work the caller was configured to treat leniently. The new `MIG-009` names the workflow file and the job so you can remove or reconcile it; migration never rewrites a workflow it did not write. A source build such as `go run ./cmd/clue validate` and a reusable workflow definition are not walls and are not reported.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.17.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.17.0 binary rejects older Cliewen skill versions as drift. Upgrading an existing repository: run `clue migrate` to preview the corpus and carrier upgrade, or run the `clue-upgrade` skill to be walked through the whole thing, and read the notices — this release adds one about a CI caller your repository may still be missing.

## [0.16.0] - 2026-08-13

### Migration

- **Upgrade the generated skills and CI caller together with `clue migrate`.** Existing `AGENTS.md` files remain adopter-owned and are never rewritten: replace any plain/light/full routing there with the new simple/full recommendation based on accepted-contract change, retain explicit user authority over integration, and keep release policy repository-local. Preview the complete migration before applying it, as usual.

### Changed

- **Agents now recommend process from whether the accepted contract changes.** Simple work — including observational analysis, fixes and regression evidence for unchanged criteria, in-contract configuration, refactors, maintenance, and editorial corrections — stays outside the Cliewen change loop, while criteria, capability, decision, policy, plan-promise, methodology, and uncovered-behavior changes are recommended for the full loop. The agent explains and reassesses its recommendation, but the user and repository retain integration authority; an explicit simple override of a full recommendation is recorded in Git trailers. Release remains each adopter's own concern rather than a Cliewen route.

## [0.15.0] - 2026-08-12

### Migration

- **No repository migration is required for this minor release.** v0.15.0 records every generated skill file in its release manifest, so a later `clue migrate` run can recognize the complete progressive-disclosure skill directory as a managed baseline.

- **Generated skills now load detailed instructions only when their workflow branch needs them.** Each `skill.md` is a short router to required references inside the same skill directory, so invoking one lifecycle entry point no longer loads every shared boundary and later branch up front. Copying the complete directory still carries the full standalone instruction set, and generation checks every entry point and reference in both distributed trees for drift.

### Changed

- **Constraint indexes now show the enforcement class that readers need.** `clue scaffold` and `clue init` append a constraint's `enforcement:` value in its index badge instead of the generic artifact status. `clue validate --index-rows` reports direct constraint rows whose existing badge disagrees with that field without failing or rewriting your curated index.

- **The read-cost report is a backlog you judge, not a number to drive to zero.** If `clue validate --read-cost` names an identity whose default slice is over budget, the repair is to inspect that artifact and either drop `links` entries a reader of it genuinely does not need or accept the entry path with a stated reason — an accepted identity keeps its row, so the count is not expected to reach zero. Never delete a link to move the count: `clue context` follows links outward only, so a removed entry is not reachable by widening with `--depth` the way an artifact beyond the bound is, and the citation leaves the corpus altogether.

- **`clue validate` now makes corpus read cost visible without turning it into a failure.** Its OK line counts durable artifacts that contain multiple rendered documents and identities whose default `clue context` slice exceeds the focused-read budget; use `clue validate --read-cost` to name both backlogs. The report ignores fenced examples and completed plans, writes no registry, and leaves the later judgment to split a file or accept an exception with the reader.

- **`clue context` now prints a bounded slice instead of everything an identity can reach.** It emits the artifact and what it links to directly, then names the artifacts one hop further out and counts the rest, so you can see what was held back and ask for it. A corpus densifies as campaigns close — a goal, a plan, or a core constraint ends up on most paths — and the old unbounded slice then returned most of the repository from an ordinary starting point, which is exactly the full-corpus read the command exists to avoid. Use `--depth=<n>` to widen, `--depth=all` for the previous behaviour, and `--stats` to see what a slice cost. An artifact inside the slice is still printed whole; the bound governs how many artifacts are read, never how much of one. If you script against this command, add `--depth=all` to keep today's output.

- **Release cuts are now short and recoverable.** A release uses a small human-merged PR without a Cliewen workspace or acceptance brief. If its build fails before GitHub creates a release, the repaired main commit automatically retries the same version; once GitHub has a release object, that version remains immutable.

- **A constraint's `source:` field is now checked, not just required to be non-empty.** `clue validate` resolves any corpus ID, file path, shared skill fragment, or managed skill named in a constraint's `source:` and reports one that resolves to nothing. If your own constraints register names something that has since moved or been renamed, point it at the current carrier.

- **`clue-verify`'s constraint checklist item now names its population.** "The change was assessed against every constraint" is replaced by a check against the constraints README index specifically, which a reviewer can actually enumerate.

- **The orient-after-merge instruction moved from the review-boundary section to durable-work state in every generated skill that carries it, and `clue-extract` now also carries durable-work state.** Reading paths are unaffected for `clue-delta`, `clue-upgrade`, and `clue-verify`; `clue-extract` gains the private-memory, mid-change-triage, no-computed-figures, and orient-after-merge rules it previously lacked.

## [0.14.1] - 2026-08-09

### Migration

- **No repository migration is required for this patch release.** v0.14.1 records its generated skill bytes so a later `clue migrate` run recognizes this release as an original managed-carrier baseline.

### Fixed

- **An explicitly `dev`-stamped `clue` build now remains a development build on a release-tag checkout.** The binary no longer inherits the tag's version through embedded module metadata, so its managed skills are not falsely reported as drifted. Unstamped `go install module@vX.Y.Z` builds still report that release as before.

## [0.14.0] - 2026-08-09

### Migration

- **Your CI caller needs two additions before draft pull requests are validated leniently.** Add `ready_for_review` to its `pull_request` trigger types and `draft-aware: true` to the `with:` block. The reusable workflow relaxes the digest gate and the acceptance-brief requirement on a draft only when the caller declares `draft-aware`, because the trigger that guarantees a strict run when a draft becomes a candidate lives in your caller, not upstream. Bumping only the workflow reference is safe and keeps today's behaviour: drafts stay strictly validated, which is red for a change that has not digested yet. `clue init` emits the new shape for a new repository.

- **Extraction review deliberately has no committed per-criterion registry: the derived report and its pinned manifest are the review material.** The report is the readable summary and mapping table; for an individual criterion mapping, follow its manifest reference and compare it with the target corpus or `clue parity` output. Cliewen deliberately does not create a second committed registry rendering every criterion, so this route involves more navigation but avoids another stored representation of the same mapping.

- **A source manifest you already wrote will be rejected until its dispositions name a source location and a plan door.** A `draft`, `human`, or `retired` entry now requires `disposition-source-location` and `plan-door` beside its `justification`, and `clue parity` refuses to load a manifest without them rather than comparing a manifest whose deferrals it cannot check. Nothing is filled in for you: only the person who ran the extraction knows which source lines warranted the deferral, and a generated placeholder would restore exactly the unaccountable deferral the requirement exists to stop. For each such entry, add the source location the disposition was read from and the milestone that will resolve it. The milestone must already be declared by a plan in the target corpus — a milestone table declares its doors through its `ID` and `Status` columns — and no two deferred criteria may name the same one, because a door that accounts for everything accounts for nothing. Re-running the `clue-extract` rehearsal against the same pinned source revision writes a manifest in the new shape.

### Added

- **A durable extraction report's counts and mapping table are now rendered from its parity manifest instead of typed.** A report could until now state a criterion population, a preserved-and-minted mapping, or a deferral set that the manifest committed beside it never contained, and every check still passed. Put those figures in one region opened by `<!-- clue:derived-from: <manifest-path> -->` and closed by `<!-- clue:derived-end -->`, then run `clue report <report-path>` to render it from the same pinned source manifest `clue parity` compares. `clue validate` re-renders the region and fails when it disagrees, when a revised manifest has left it stale, or when the manifest it names cannot be read, so a typed figure is no longer a way to write one. Everything outside the region stays your prose, and a corpus with no such region is unaffected.

- **Deferred migration criteria now carry an inspectable source and resolution door.** A `clue parity` source-manifest disposition for a draft, Human, or retired criterion now names the specific source location and the target plan milestone responsible for it. Parity rejects a milestone that the target corpus does not declare or that another deferred criterion already claims, and it reports the number of deferred criteria on every run, so a migration's outstanding proof work remains visible without adding migration fields to ordinary greenfield criteria.

- **Migrations now continue with independent safe updates when an optional CI caller was never materialized.** `clue migrate` still reports the absent caller and points to `clue init` to create it, but it no longer lets that unrelated absence block a ledger backfill or another safe planned update. Existing callers whose content cannot be recognized safely still stop the migration rather than being overwritten.

- **Cliewen's migration contract is now proven as one disposable end-to-end fixture.** Numeric-archive and opaque-identifier source shapes now exercise the report-only rehearsal, an explicitly approved mutation, target validation, a clean `clue parity` comparison, and a clean `clue carriers` reconciliation together. The fixture also confirms that archived numeric and source-owned opaque identities cannot be reused, and that each required parity and carrier failure path is rejected. It uses fixture source material only: a source fixture's own test result is never treated as Cliewen acceptance evidence.

- **`clue validate` now cross-checks every ID against a persisted identity ledger, and `clue id next` allocates through it.** Until now, allocation for every ID prefix was scan-and-max: the corpus was the registry, so once an artifact's file was deleted its number could silently be reissued later, colliding with historic evidence, commit history, or an external reference that still carried the deleted artifact's original meaning. `clue migrate` now backfills a `.clue/id-ledger.yaml` the first time it sees a repository without one — one entry per currently-live ID, with each prefix's counter seeded at its current maximum, so nothing already issued is renumbered. From then on, `clue id next <prefix>` allocates the next ID as an O(1) counter increment instead of a corpus scan; after creating its artifact, use `clue id live <id>` to promote the reservation. `clue validate` rejects a live artifact that is absent from the ledger or still marked reserved or retired. A repository that has not yet run the backfill is unaffected — this is opt-in until you migrate.

- **`clue parity` compares a source mapping's pinned manifest against what the corpus actually contains.** A brownfield extraction could until now claim a migration PR carries every criterion the source declared with no check that the claim still holds once the source is deleted. The `clue-extract` rehearsal now writes a source manifest naming the exact source revision and location, and every classified reference's proof class, direction, and evidence location, or a declared exclusion, or a `draft`/`Human`/`retired` disposition with a justification. `clue parity <source-manifest> [path]` derives the matching target manifest from the current corpus and identity ledger and reports every missing criterion, orphaned tag, changed direction or evidence location, stale source fingerprint, and unjustified disposition; `--out` writes the same deterministic report to a file for a migration workflow to upload as a CI artifact. A clean run is the only passing result.

- **Brownfield extraction preserves a source repository's in-flight pending change as a durable `imported-change` record instead of discarding its task graph.** Until now, extracting a source repository's still-open pending change reduced it to a milestone row and a draft capability, and its `tasks.md` — the dependency order between tasks and the trace from a task to the criterion it proves — simply died. A new `docs/imported-changes/` record instead pins the source change's origin, intent, and design rationale, links its dependencies on other such records or the capability it feeds, and carries a proof-links table from source task to target criterion. Its status is `in-progress` or `complete`; `clue validate` rejects a `complete` record naming a proof-linked criterion that does not exist, is `@draft`, or is retired, while an `in-progress` record may still name work not yet proven. Extraction no longer deletes an incomplete source change until its record reaches `complete`.

- **A migration can now fail CI on a stale, lost, or missing operational carrier — a CI workflow, an instruction file, a freshness check, a registry, a link, or a diagram asset — not only on a criterion or evidence gap.** Until now `clue validate` and `clue parity` could both stay green while a migration silently dropped a source repository's own CI gate, broke a freshness check, or left a diagram nobody re-linked, because none of those is an acceptance criterion. The `clue-extract` rehearsal now writes a pinned carrier inventory alongside its source manifest, naming every operational carrier found and either its mapped target path plus a content fingerprint, or an explicit `blocked` marker with a reason when no target exists yet. `clue carriers <inventory> [path]` reconciles it against the current corpus and reports every stale deleted-path reference, lost fingerprint, and missing asset; `--out` writes the same deterministic report to a file for a migration workflow to upload as a CI artifact, the same way `clue parity` already does. A clean run is the only passing result.

### Changed

- **A push now claims nothing, and marking the pull request ready is the only readiness claim.** Until now the skills treated opening a PR as asserting a reviewed candidate, so unfinished work — including finished-looking review repairs — waited in a local worktree, where one was silently lost before a merge. Now every working session that changed anything ends by pushing the change branch, the pull request opens as a draft at the proposal commit (a light change at its first commit), and "ready for review" is the explicit act that binds green verification and a clean agentic review pass to the exact hosted head; a later substantive edit returns the PR to draft until its new head earns the same binding. On a draft, the CI digest gate runs without `--forbid-changes` and no acceptance brief is required — both bind when the PR is marked ready and on `main`, and a draft cannot be merged, so the merge gate is unchanged. Because publication starts with the first commit, the pre-publication rebase window is gone: a newer accepted `main` is always incorporated by merging it into the branch. The spec-first pause no longer asks whether to push; the proposal is already visible on the draft.

- **Routing hubs now send light and full changes to one canonical review boundary.** The detailed hosted-PR handoff and supported merge modes are maintained in the generated skills, while each hub keeps the quick classification, plain-work route, focused corpus-reading path, and repository conventions. This removes duplicate procedure without making an agent choose between competing versions of the same review rule.

- **Agentic review now stops when its own blocking gate is clean, runs at most a set number of passes, and asks you before running more.** A reviewer brief can still point at risks, but it cannot redefine severity or turn computed counts and arithmetic disagreements into publication blockers; wrong, missing, or reused identities remain blocking. The loop ends on the first pass that finds nothing blocking — no pass is ever run to reach a number. The maximum defaults to five, and when it is reached with blocking findings outstanding the loop stops, tells you what they are, and asks whether to continue; it never publishes on a reached maximum and never keeps going on its own authority. The number is stated in one constraint and nowhere else in the guidance, so you can set a different maximum for your repository in your own `AGENTS.md` conventions.

- **A task you mark infeasible must still say why; the rule to tick tasks the moment they complete is gone.** `clue validate` continues to reject a `[-]` line with nothing after its checkbox, because a skipped task with no reason is indistinguishable from one nobody finished. What no longer binds you is the timing: ticking a batch of completed tasks when you get to them is fine, on a file the digest deletes anyway.

- **`CONTRIBUTING.md` now tells contributors to allocate a change identifier with `clue id next CH`.** It previously said to take the next free number visible in git history, which the identity ledger replaced — following the old instruction re-mints an identifier a deleted artifact once used, and `clue validate` rejects the result.

- **The documented local whitespace check now compares your branch against its base, as CI does.** `git diff --check` on its own compares the working tree with the last commit, so a whitespace defect that is already committed passes locally and fails on the pull request. The contributor guidance and both pull-request templates now name the base-to-head form.

- **The guide and both routing hubs now name all seven commands that print the behind-a-release notice.** `clue id` and `clue report` print it too; the prose listed five and understated what the tool does.

- **The decisions folder now states that an expensive-to-revisit rejection earns its own record.** A rejected option was already kept as history, but nothing said when refusing an option is itself a decision. It is one whenever re-proposing the option later would be expensive — a route not taken, an interface declined, a mechanism ruled out — and it routes by the same reversal-cost test as any other decision. A rejection buried in a findings document is reachable only by someone who already knows which investigation examined it, which is how a settled question gets re-argued; a record makes the refusal findable from the folder where a reader looks for decisions. A rejection that is cheap to revisit stays a paragraph. `clue init` emits the updated wording for new repositories; nothing existing is rewritten and no check changes.

- **An authorized change that depends on unmerged work must now say so where it can be reviewed.** Its committed workspace records the base, the human authorization, and the unaccepted meaning its merge would bind; its acceptance brief repeats the same facts for the human merge decision. This disclosure does not make the base accepted, permit an agent to merge either change, or make validation depend on forge state.

## [0.13.0] - 2026-08-05

The release that notices you're behind before you ask, hands you a skill to catch up, and stops charging a review's full price for a stale sentence.

### Migration

- **A rule in your register may say it is waiting for a check that now exists.** The `C-001` that `clue init` scaffolds declared `enforcement: agent` with a promotion trigger asking for exactly the prose-layout lint this release ships, so `clue migrate` now reports it: set `enforcement: machine` and replace the promotion trigger with a **Checked by:** line. Nothing is rewritten for you — the class is one line but the trigger beside it is prose in a file you own, and half-repairing it would leave your register contradicting itself. A constraint you wrote yourself is never reported, whatever class it carries: your promotion trigger is yours to call satisfied. Like the other reports, it is a notice and never blocks an upgrade.

- **Your hub probably does not ask whether you are behind.** The line is emitted by `clue init` into a new `AGENTS.md`, and an already-onboarded repository never re-runs it — so `clue migrate` now reports a routing hub that never names the release check, and an absent hub too. Neither is repaired, because your hub is your own routing prose and your repo-local conventions live in it; a mechanical edit would take your words with the line. For a missing hub, run `clue init`. For the one you wrote, add a line telling the agent to run `clue latest --quiet` when it starts. The report stays quiet for a hub that already names it, in backticks or in plain prose, with or without `--quiet`. Like the entry-point report, it is a notice and never blocks an upgrade.

### Added

- **`clue validate` now enforces five conventions that used to rely on an agent remembering them.** Hard-wrapped prose fails, naming the line the paragraph continues on. A `[-]` task with nothing after its checkbox fails, because an unexplained skip is indistinguishable from an abandoned one. A `proposal.md` that names no plan item and never says `plan-less` fails. A decision without `author` and `accepted-by`, or a capability without `goal`, fails; an empty `accepted-by` list counts as present, because an unsigned decision declaring itself unsigned is the record. And a plan table declaring a `Status` column has its cells read against `todo | doing | done | dropped`; a table with no status column is not a milestone table and is not read. If your corpus already followed these, upgrading changes nothing; if it did not, each finding names the file and the line you open to.

- **`clue latest` tells you whether you are behind, and how to catch up on the machine you are on.** Until now nothing in Cliewen could distinguish being up to date from being unable to tell: a binary and its skills installed together stay consistent forever, so `clue validate` passes and `clue migrate` reports "no changes needed" however old they are. The new command asks the release list and reports both versions. When you are behind it prints one installation route — the PowerShell script on Windows, the shell script on macOS and Linux, `go install` pinned to the release where no prebuilt binary exists — and then the `clue migrate` preview-and-apply sequence, because moving the binary alone is what *produces* a drift report rather than what resolves it. It installs nothing and writes no file in your repository, with or without flags. If it cannot reach the release list — offline, a timeout, a rate limit, an answer it does not recognize — it says so calmly and exits 0, so it is safe in a script or a CI step; never make it a required check, because another host's uptime must not gate your merge. `--quiet` prints one line when you are behind and nothing at all when you are not, for a coding agent's session start where every line is context, and `--timeout` sets the request budget if the default three seconds is wrong for where you run it. The answer is cached in your user cache directory for a day, so running it often costs no requests, and a cache that cannot be read or written is simply ignored.

- **`clue validate` counts index rows that only restate their own link.** These accumulated in every repository, one per artifact, because the generator wrote them — so they are reported on the OK line and never failed on, and `clue validate --index-rows` names the file and target for each one. Upgrading cannot turn a green repository red because of them. Nothing repairs these rows for you: regeneration deliberately preserves any row whose target still exists, so the count goes down as you edit them by hand.

- **`clue` now tells you when you are behind, without being asked.** `clue latest` only helps someone who already knows it exists, and the upgrade skill only runs when someone asks to upgrade — which is the request nobody makes when nothing has told them there is anything to upgrade to. So the ordinary workflow commands — `clue context`, `migrate`, `refs`, `init`, `scaffold` — now print one line to standard error when a newer release exists. It is the update notice `gh` and `npm` have trained you to expect: one line, never on standard output, never changing an exit code, cached for a day so repeating it costs no request, and silent when you are current, offline, or unable to tell. Working offline costs you nothing either: if the release list does not answer — offline, a timeout, a rate limit, or a reply it does not recognize — that is remembered for an hour, so a session with no network, or one behind a rate limit, asks once instead of once per command. Only the unasked notice honours it — `clue latest` always asks, so fixing your network is noticed straight away.

  It is deliberately narrow about where it shows up. Never from `clue validate` — a verdict about your repository stays about your repository — and never from `clue version`, which answers instantly and offline forever. Never when `CI` carries a value — `CI=` is how a shell says "not CI", so your own machine keeps the notice. And never when `CLUE_NO_UPDATE_NOTIFIER` is present at all, empty included, which is the switch if you want the tool to say only what it was asked. It does not require a terminal, deliberately: your coding agent reads a command's output through a pipe, and a notice it could not see would be a notice for nobody. What stays fixed is what a script consumes — standard output and the exit code are byte-identical with the notice and without it.

  The `AGENTS.md` that `clue init` materializes also asks your agent to run `clue latest --quiet` before its first tool call, which covers the sessions no command reaches — a question, a review, a conversation. We tried that line on its own first and watched a real agent read straight past it into the work it had been given, so it is now the fallback rather than the mechanism. Cliewen still ships no configuration for any assistant; if you want it to run deterministically at session start, wire the same command into your own tool's mechanism, in your own file. One case nothing can announce: a `clue` too old to have the release check has no notice to print, so `unknown command "latest"` is itself the answer — that binary is behind.

- **Already-onboarded repositories now have an upgrade skill.** `clue-upgrade` checks whether there is a release to take up, reads that release's migration notes, and asks whether you want to upgrade now or later. On your yes it guides a normal reviewed change — green baseline, branch, coordinated migration, every notice resolved, verification, and a pull request — but it never chooses for you or merges it. It contains no copied install command: `clue latest` prints the one for the machine it is running on.

### Changed

- **A review no longer spends the same effort on a stale sentence as on a real bug.** `clue-verify`'s findings are now classified blocking or advisory, and only the blocking set gates a pull request: a corpus-breaking defect, wrong behaviour, a false normative claim in a live carrier, or a criterion its evidence does not hold. A stale figure, wording that drifted without asserting anything false, an inaccurate comment — those are named in the verification evidence and repaired when you think they are worth it. Two things follow. Repairing an advisory finding no longer restarts the review, so the loop terminates instead of running until someone gives up; and a new pass is scoped to what changed plus the carriers those files declare, rather than re-auditing the whole change every time. The loop still runs until no blocking finding remains, and nothing is reclassified to make a change publishable.

- **A durable record no longer states a number a command can compute.** An artifact count, a coverage percentage, a reported population size: write the command instead. A figure in prose is a hand-maintained obligation that goes stale on the next change, that every later reviewer re-derives, and whose repair writes fresh prose carrying fresh figures — so the finding regenerates rather than converging. Measurements that are the point of a record, an analysis's results or a milestone's observed evidence, still belong there, stated with what produced them and when.

- **A constraint now says who holds it, not just that nobody does yet.** `enforcement` gains a fourth class, `partial`: a named machine holds a stated subset and a stated residual does not leave judgment — the shape most real rules actually have. A `partial` constraint declares **Checked by** and **Residual**, a `human` one declares **Residual**, and `clue validate` requires those declarations, so a rule cannot claim a machine without naming it or claim permanence without saying what the judgment costs when it fails. `agent` is unchanged and still means "waiting for a machine check", which is still what the count on the OK line counts — a rule leaves it by gaining a real check or by being declared, never by relabelling. Your existing registers keep validating exactly as they did.

- **`clue validate` will not grow git-diff context, and now says so.** Four rules in Cliewen's own register were queued for a check that would have needed one — did this change add a changelog entry, weaken a test, edit a finished plan, touch the core without a decision. The judge reads the repository as it stands and never a diff or a base revision: a verdict computed from a transition depends on which branch you are standing on and how deep your clone is, so two people with identical files would get different answers. Rules about what a change *did* belong to a machine that is allowed to have a base — your CI, a release gate, your forge's branch protection — and Cliewen's register now names which machine holds each of them.

- **The skill-drift message now names both ways out.** It used to state the disagreement and stop — "drift — reinstall the skills or clue" — leaving you to work out which side to move, and never mentioning that staying put is a legitimate answer. It now names `clue latest` for the upgrade recipe, `clue migrate` for moving the repository, and both halves of staying where you are if you would rather: the exact release to install, and the `clue-version` pin that keeps your CI caller on it. What the rule decides has not changed.

- **A new index row now tells you what it links to.** When `clue init` or `clue scaffold` added a row for an artifact you had just written, it labelled the link with the file's own name — `- [ADR-039-versioned-corpus-migrations](ADR-039-versioned-corpus-migrations.md)` — which says nothing the link did not already say, and left the folder's index unable to show a record's title or status without opening every file. A new row now states the record: its `id — title` as its frontmatter spells it, then its status. Rows you already have are left exactly as they are, curated wording and all, so nothing you wrote is rewritten; this changes only the rows added from now on. An artifact whose frontmatter cannot be read still gets the plain link rather than a half-formed row.

- **A new index row now also says what the artifact is about.** A title tells you what a record is called, not what it says, which is usually what you are deciding on — and it is why a repository that adopts Cliewen often keeps its own hand-written index in the same folder, with a description column Cliewen did not generate. A row added from now on carries a sentence taken from the artifact's own body after its status: the paragraph under the H1 where you wrote one, otherwise the first sentence under the first heading. Treat it as a first draft. It reads well for a capability README, which opens by saying what it delivers, and badly for a decision, which opens by describing the problem it removed — so the seeded sentence for an ADR will often state a defect in the present tense until you correct it. Your correction is permanent: regeneration never rewrites a row that already exists, and nothing backfills a description into the rows you already have. An artifact with no readable sentence keeps the shorter row rather than gaining an empty tail, and any link in the sentence is reduced to its label so a row cannot claim to cover a second artifact.

- **`clue validate` counts index rows that state their record but not what it is about.** The companion to the filler-row count, reported on the OK line and named by `clue validate --index-rows`, never failed on — almost every such row is one the tool wrote before it seeded descriptions, and the rest are artifacts whose body holds no sentence to read. The two counts do not overlap: a row restating only its own link belongs to the first. Nothing clears either count for you, because regeneration preserves any row whose target still exists, so the number falls as you edit rows by hand. `clue validate --index-rows` names the ones in your own corpus.

### Fixed

- **Cliewen no longer rejects useful diagram links or assets.** Local and external image links, including SVG, and image files under `docs/` remain valid corpus content. `clue validate` stays offline and does not fetch image targets. Choose Mermaid when it clearly communicates the diagram, embedded ASCII art for structures it represents best, and SVG when neither is adequate, such as a complex C4 context view. Brownfield extraction now preserves each link and asset: it retargets a source link only when the conversion mapping is deterministic, otherwise it reports the gap and does not delete the source target.

- **Extraction no longer discards JVM evidence it cannot attribute.** A multi-tagged executable or class-level criterion tag is now a rehearsal finding: the migration records its location, identities, assertions or structural scope, and proposed resolution before source tests change. After human direction it either becomes attributable one-criterion tests, or receives an explicit recorded primary/dedicated-proof disposition; a class-level structural criterion may remain `@draft` only with its source location and a named plan door when the necessary new test is out of scope. A normalizer may report the ambiguity but never silently delete, choose, or relocate a tag.

- **`clue migrate` can add the new upgrade skill to a recognized older set.** If every remaining managed carrier exactly matches a supported release, the preview adds `clue-upgrade` with the newer release's bytes and names both releases. A missing, partial, or edited set still stops the complete migration; the command never guesses from one matching file or overwrites a repair you made.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.13.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.13.0 binary rejects older Cliewen skill versions as drift. Upgrading an existing repository: run `clue migrate` to preview the corpus and carrier upgrade, or run the new `clue-upgrade` skill to be walked through the whole thing, and read the notices — this release adds one about a promotion trigger your own register may already be waiting on.

## [0.12.0] - 2026-08-02

The release where an adopted repository stops handing Claude Code the manuals without the instruction to open them.

### Migration

- **If you use Claude Code, your repository is probably missing its entry point.** Claude Code reads `CLAUDE.md` and never `AGENTS.md`, so until now an adopted repository gave it the five lifecycle skills and none of the routing that says when to use them. `clue migrate` now reports this, in both shapes it takes: no `CLAUDE.md` at all, or one that exists without importing the hub. Neither is repaired for you. For a missing file, run `clue init` — it creates the pointer and, as always, overwrites nothing else. For a `CLAUDE.md` you already wrote, add a line containing just the import — `@AGENTS.md` at the repository root, `@../AGENTS.md` if your entry point lives in `.claude/`, because Claude Code resolves an import against the folder of the file holding it; that file is yours and no Cliewen command edits it. The report names the spelling for the file it found, and it stays quiet for an entry point that already reaches the hub — including one that names the import inside a sentence, which Claude Code loads just as it loads a line of its own, and one that is a symlink to the hub. The report is a notice, not a blocker: an upgrade still applies normally while you decide.

### Added

- **`clue init` emits a `CLAUDE.md` that points at `AGENTS.md`.** It exists because Claude Code loads that filename and not the cross-agent one, and it contains nothing but the import and the reason for it — every rule stays in `AGENTS.md`, where every assistant sees the same text. The file is yours from the moment it lands: add Claude-specific instructions below the import if you want them, and neither `clue init` nor `clue migrate` will touch it again.

### Changed

- **The skills now say when a plan closes.** Marking a milestone done already belonged in the implementing change's merge digest; closing the plan is the same bookkeeping, and nothing said so. The change that completes a campaign's last milestone now also sets that plan `completed` in the same digest, and designates a successor plan there when one is decided — not having decided one is no reason to keep a finished plan open. Because a completed plan is immutable, every milestone's evidence must be in the table before that digest lands. The generated skills, the AGENTS.md routing hub, the plan folder's README, and the public change-loop guide all state it, so an agent meets the same rule wherever it looks, and the pre-merge verification checklist now asks for the closure instead of accepting a ticked milestone as complete bookkeeping. Existing repositories pick this up in the refreshed skills; a repository's own `AGENTS.md` and `docs/` prose are yours, so `clue init` and `clue migrate` leave them untouched — the new wording reaches those files only in newly initialized repositories.

### Fixed

- **`clue migrate` now tells you which release it is about to write.** Its preview line for a generated skill named the release it *recognized* your copy as, not the one whose bytes it writes — so upgrading from 0.11.2 read "replace generated carrier clue-plan/skill.md with release 0.11.2 content", which looks like a downgrade and was reason enough to refuse the upgrade. The line now names both facts in the places they belong: what it recognized, and what it writes. For a file your release never shipped at all, the add line no longer credits that older release with content it does not contain. Which bytes get written has not changed — only the description of them, and a preview you cannot trust is worse than no preview.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.12.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.12.0 binary rejects older Cliewen skill versions as drift. Upgrading an existing repository: run `clue migrate` to preview the corpus and carrier upgrade, and read the notices — this release adds one about your Claude Code entry point, and it is the first thing to act on if your team uses Claude Code at all.

## [0.11.2] - 2026-08-01

The release that lets 0.10.0 repositories upgrade at all.

### Migration

- **If your last upgrade was refused, run `clue migrate` again.** On 0.10.0 and 0.11.0 the command could report your generated skills as locally edited when they were untouched, and a finding stops the whole plan — so nothing was upgraded, including the pinned `clue-version` and the CI caller. Rerunning with this release plans the work normally. Nothing was written incorrectly and no repository needs repair. A skill you really did edit is still reported and never overwritten, exactly as before.

### Fixed

- **`clue migrate` no longer refuses to upgrade a repository running 0.10.0 or 0.11.0.** The command recognizes a generated skill as safe to replace by matching its bytes against the release that wrote it, and the published digests for those two releases were never recorded. An untouched skill was therefore reported as locally edited, and because a finding blocks the whole write set, nothing was upgraded — not the skills, not the pinned `clue-version`, not the CI caller. If your last upgrade said your managed carriers "differ from every supported generated release", they did not; run `clue migrate` again with this release. Nothing was ever written incorrectly, and no repository needs repair.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.11.2`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.11.2 binary rejects older Cliewen skill versions as drift. Upgrading an existing repository takes one more step than usual: run `clue migrate` to preview the corpus and carrier upgrade, and expect it to list any external reference that names no repository — it reports those and repairs none, because nothing in the file says which repository was meant.

## [0.11.0] - 2026-08-01

The release where a reference that leaves the repository has to say where it goes, and checking whether it still arrives stays out of the judge.

### Migration

- **External references must now name what they point at.** A bare forge number such as `#42` fails validation: it silently means "this repository" and is wrong the moment it does not. Write the full address of the target instead — a pull request, an issue, a wiki page, and a published document are all written the same way, so nothing assumes a particular forge. Citations that stay inside your repository are untouched: an artifact keeps its bare ID and a file its relative path. `clue migrate` reports every unqualified reference with its file and line but never repairs one, because nothing in the file says which repository was meant and guessing would make a wrong reference look deliberate. An ordinal or a colour literal written bare in prose — `the #1 cause`, `#777777` — is read as a citation for the same reason a real one is, so put it in a code span, which is ordinary markdown practice anyway. A citation of an artifact in another repository's corpus is written `clue:owner/repo/ID`, with the revision that was proven when it points at foreign acceptance evidence; a half-written one now fails rather than sitting there looking complete.
- **Corpus-contract upgrades now have a safe path.** Preview `clue migrate` before writing; apply the complete plan with an explicit `--reversal-cost=low|high` choice. It updates deterministic corpus fields, recognized generated skills and mirrors, and the thin CI caller together, while reporting ambiguous syntax and local edits without overwriting them. `clue init` remains non-destructive.

### Added

- **`clue refs` checks whether the addresses your corpus points at still work.** It resolves each one and reports it as reachable, restricted, redirected, gone, or unreachable. Only a gone address is an error. A restricted one — a private repository, an internal wiki — is a normal, permanent answer rather than a problem, and an outage or a timeout is reported as unknown, so someone else's downtime can never condemn a corpus that has not changed. Redirected addresses are listed with their new location and rewritten only when you ask with `--apply`; addresses inside a completed plan are reported but never rewritten, because they record what was observed at the time. This command deliberately runs outside `clue validate` and must never be a required check.

### Fixed

- **Java and Kotlin tests can no longer borrow acceptance evidence from unrelated methods in the same file.** `clue validate` now credits a JVM criterion, proof type, and positive or negative direction only when all three belong to one supported executable through literal JUnit method tags or a stable test name. Parameterized and nested JUnit tests are handled explicitly; class-level, ambiguous, dynamic, or otherwise unsupported evidence syntax is diagnosed instead of guessed. Brownfield extraction no longer promises an external ArchUnit rule that it did not install.

### Changed

- **New adopters no longer fork the CI wall to adapt it.** `clue init` now emits a thin caller for Cliewen's upstream reusable validation workflow, pinned to an immutable source reference. Runner labels, vendored-versus-release binary delivery, and a writable staging directory remain caller-owned choices; scope detection, checksum verification, the unarmed warning, the acceptance-brief gate, and `clue validate --forbid-changes` update upstream in one place.

- **Full Cliewen changes now have one supported pull-request merge shape.** Configure the protected default branch to use a human-controlled merge commit and disable squash and rebase-and-merge, so the proposal, implementation, digest, and durable corpus history remain reachable in Git instead of depending on the forge's pull-request record. The setup guide and disposable branch-protection probe verify the same boundary before adoption.

- **Brownfield criteria keep their stable identities during migration.** `clue validate` now accepts canonical IDs such as `SNAP-SQS-001` and `ADP-045b`, preserves them through links, coverage, retirement, and Go/JVM/Cucumber evidence, and rejects ambiguous or malformed variants instead of forcing a renumbering. The extraction guidance explains the same deterministic preservation and minting rule, so existing test tags can continue to resolve.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.11.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.11.0 binary rejects older Cliewen skill versions as drift. Upgrading an existing repository takes one more step than usual this time: run `clue migrate` to preview the corpus and carrier upgrade, and expect it to list any external reference that names no repository — it reports those and repairs none, because nothing in the file says which repository was meant.

## [0.10.0] - 2026-07-30

The release where adopting into an existing repository pauses to check its own work first, and analysis claims only what its evidence actually proves.

### Changed

- **Brownfield adoption now pauses for a safe extraction rehearsal.** Before an agent changes an existing repository's documentation, tests, routing, or source corpus, it writes a report of the intended conversion, IDs, uncertainty, conflicts, deletions, and follow-up doors. Conflicts stop for your decision, and the same proposed change cannot mutate the repository until you explicitly direct it to continue.

### Fixed

- **Analysis findings now say what their evidence can actually prove.** `clue-analysis` distinguishes a clean disposable environment from a prepared machine with local prerequisites, so a passing prepared build is not presented as onboarding reproducibility. Percentage and statistical claims now declare their versioned corpus and population, eligibility and exclusions, sampling, uncertainty, and quality boundary instead of looking more certain than their evidence permits; adoption analysis also makes governance and process changes explicit instead of treating scaffolding as neutral.

- **Extraction and evidence guidance now matches what `clue validate` already supports.** New or revised machine-proven criteria use classified positive and negative Go, JVM, or Cucumber evidence, with an explicit single-direction exception; genuine Human proof lives in the pull request acceptance brief; and `@draft` can phase one unfinished criterion without holding its capability back. The guide and generated skills now preserve the one-reference rule only for unannotated legacy criteria and say plainly that `clue` validates evidence references but does not execute tests. The protected thread is described consistently as ending in acceptance evidence, so Human proof is no longer excluded from Cliewen's core promise.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.10.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.10.0 binary rejects older Cliewen skill versions as drift.

## [0.9.0] - 2026-07-28

The release where Cliewen makes evidence honest from test shape to human acceptance, while focused context keeps the method proportionate to the task.

### Added

- **`clue context <id>` loads the part of the corpus a task actually needs.** Give it an artifact, acceptance-criterion, or milestone ID and it prints the declaring artifact plus its transitive outgoing-link dependencies in deterministic order, with complete Markdown content. Generated and repository agent instructions now use that focused slice after classifying a task instead of requiring a full-corpus read. The change loop still treats product behavior as a full change even when a criterion already exists: the first adopter-history measurement found real workspace cost but no behavior-under-existing-criterion example that would justify weakening the behavior-to-evidence review boundary.

- **Inferred meaning now has a useful boundary instead of an ever-growing counter.** Every extracted non-decision says whether reversing its meaning is cheap or expensive. Cheap findings may remain inferred without becoming permanent warning noise; expensive inferred meaning cannot silently sit behind an active capability. `clue validate` now reports those activation blockers separately from inferred decisions awaiting human verification. When later evidence shows that a green corpus described the wrong behavior, an incident analysis can link the failed capability or criterion, and `clue validate --reality-gaps` derives the affected-capability list without adding a registry or connecting to production telemetry.

- **`clue validate` now checks the shape of acceptance-criterion evidence.** A new or revised criterion states whether its proof belongs at the unit, integration, or end-to-end boundary, and the validator requires tagged positive and negative evidence at that boundary. Go test names, JVM tags, and Cucumber feature tags all carry the same information, so a test that merely mentions a criterion no longer looks like complete coverage. Existing criteria keep their previous one-reference contract until you revise them; a genuinely one-direction scenario can say so explicitly.

- **Pull requests now tell the human what still needs human judgment.** A full Cliewen change starts with a compact acceptance brief: the plan item it serves, its changed criteria and scenarios, an advisory check of whether each referenced test actually exercises that scenario, and the decisions merge would bind. CI rejects a brief left at its template placeholders, but does not pretend that this semantic judgment is machine-checkable. A human can also request a spec-first pause after proposal when a consequential design should be discussed before implementation begins.

- **A criterion that is deliberately verified by a human, not by a test, now has an honest way to say so.** Declaring `Test-type: Human` tells `clue validate` that this criterion is proven by the acceptance brief, not code — no test is required, and the naming rule that already lists every changed criterion in the brief is that proof. A separate `@draft` tag on a criterion's line marks it as not yet proven for any reason; the criterion is exempt from the test requirement without being retired, and its capability no longer has to stay in draft on account of it. `clue validate --coverage` prints each capability's proof state — covered, partial, or gap — computed fresh every run rather than a file you maintain by hand.

- **Retiring a record now leaves a trail `clue validate` can check.** Deleting a capability, decision, or other corpus record and pointing to what replaced it used to rely on prose and memory. A new `supersedes:` field on the successor names the retired ID directly, and `clue validate` fails if that ID's file is still on disk (the retirement wasn't actually done) or if anything else still links to it. Criteria tombstones and completed plans are unaffected — they were never meant to disappear.

- **Cliewen installs from inside Claude Code.** `/plugin marketplace add cliewen/cliewen` followed by `/plugin install cliewen@cliewen` adds one skill, `/cliewen:setup`, which works out your platform, installs `clue` with the same checksum-verifying script the guide documents, checks that the binary reports a release version, and then asks before running `clue init` — nothing is written into your repository until you agree. It installs the binary and nothing else: the five skills that run the Cliewen loop are not in the plugin, and will not be. Those are committed files that `clue init` writes into your repository, each stamped with the version of the binary that wrote it, and `clue validate` fails if the two ever disagree. A plugin's files live in a per-user cache instead, outside where that check can see them and shared across every repository you open, so a bundled copy would quietly contradict any repository pinned to a different release. The new *Install from Claude Code* page explains the boundary and says which route to use where; CI should keep using the pinned, checksum-verified binary, never a plugin.

### Fixed

- **Review fixes can no longer disappear between coding agents without an explicit warning.** Reviews of an open pull request now name the exact hosted commit they cover, and real findings stay as unresolved review conversations until a reviewed fix reaches the pull request. Whichever agent edits the branch owns that update through commit, review, normal push, and hosted-head confirmation; if another agent moved the branch, the pull request already merged, or the reviewer cannot publish a resolvable finding, the agent stops and says the pull request is not merge-ready. Different authors and pull requests still proceed in parallel, and hosts that require conversation resolution can block a known unfinished repair at merge.
- **The 0.8.0 release page was published empty.** If you opened the 0.8.0 release looking for what changed, you found nothing there — the notes existed in `CHANGELOG.md` and in the repository, but the published page was blank. The page has been corrected in place; the downloads and their checksums were never affected and have not moved. The cause was a build setting that silently discarded the release notes it was meant to protect, and the release now reads its own published page back and fails if it does not match the reviewed notes, so a release can no longer succeed while saying nothing.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.9.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.9.0 binary rejects older Cliewen skill versions as drift.

## [0.8.0] - 2026-07-27

The release where installing `clue` stops being a six-step errand, and where the guide finally argues its own case.

### Added

- **`clue` installs with one command.** `curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, or `irm https://cliewen.dev/install.ps1 | iex` on Windows, replaces reading a platform table, downloading a binary, checking its SHA-256 by hand, renaming it, making it executable and editing your `PATH`. The script works out your platform, fetches the matching binary, and checks it against the release's `SHA256SUMS` before it writes anything — if that check fails, nothing is installed. It needs no administrator rights, and `CLUE_INSTALL` and `CLUE_VERSION` let you choose the directory and the release. Upgrading is the same command again. The manual download is still documented, unchanged, for anyone who prefers it or whose machine cannot run the script. If you already run Cliewen in a repository, note that upgrading the binary does not touch the skills committed there, so `clue validate` will correctly report drift until you update those too; the guide's *Operate safely* page explains how.
- **The guide now explains why Cliewen works the way it does.** If you are deciding whether to adopt it, the other pages tell you the rules; the new page, *The design of Cliewen*, gives you the argument. It says what problem the method is answering — that accepting a change, not writing it, is what agents made scarce — which failures of the earlier approach each rule repairs, which three parts cannot be changed without an explicit decision, what each principle costs you in tokens and time, how you extend the method with your own rules, and what Cliewen does not solve, including the gaps still open today.

### Fixed

- **A release can no longer ship a `clue` and skills that disagree about their version.** The version came from the git tag, while the skills carried a version written by hand, and nothing compared the two — so a forgotten bump published a binary and a skill set that contradicted each other. You would have met that as a drift error in your own repository, after installing both halves, with nothing you had done to explain it. Cutting a release now runs the same drift check you run, stamped as the tag, before anything is built: a mismatch stops the release and names both versions, so the pair you download always agrees with itself.
- **A guide link pointed at a finished plan.** The corpus page invited you to browse Cliewen's "active public campaign" and linked one that finished several campaigns ago. It now links the plan actually being worked on.

### Install

`curl -fsSL https://cliewen.dev/install.sh | sh` on macOS and Linux, `irm https://cliewen.dev/install.ps1 | iex` on Windows, or `go install github.com/cliewen/cliewen/cmd/clue@v0.8.0`. You can still download a prebuilt binary from the release assets and verify it against `SHA256SUMS` by hand; those asset names are unchanged, so a vendored CI wall pinned to an earlier release keeps working exactly as before. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.8.0 binary rejects older Cliewen skill versions as drift.

## [0.7.0] - 2026-07-25

Mostly about moving a repository into Cliewen when it already keeps decision records of its own, plus two fixes for `clue` judging the same files differently depending on where it ran.

### Added

- **Decision records you already have convert automatically.** If your decisions live in `docs/decisions/` or `doc/adr/` as MADR records (3.x or 4.x) or in the older Nygard style, the `clue-extract` skill now converts them by stated rules instead of improvising. Your numbering survives as each record's ID; a record with no number, or one whose number is already taken, gets one assigned the same way on every run, so re-running the conversion reproduces the same result. A record you rejected still reads as rejected rather than as something you adopted, and a proposal you never acted on becomes an open question instead of a decision that merging would make binding. The original status is kept in the record's text, and a superseded record links to the one that replaced it. Titles, slugs and dates all have a stated destination.

### Changed

- **`accepted-by:` now means one thing: a human approved this record here.** It records approval given at Cliewen's own merge gate — a pull request approval, a review comment, a written "approved" — and nothing else. If an imported record already named who decided, who was consulted and who was informed, those names, roles and dates are kept in the record's text, but the field itself starts empty, exactly as it does on any record nobody has signed yet. The five shipped skills and both copies of the decisions README say this the same way now.
- **Converting an existing repository copes with what real repositories look like.** Agents are pointed at the converted documentation from every instruction file your repository actually has — `AGENTS.md` plus files like `CLAUDE.md` or `.cursor/rules` — instead of assuming `AGENTS.md` is the only one. A repository too large to give every acceptance criterion its tests in one go may now leave those capabilities marked `draft` on purpose, said plainly in the conversion report, rather than the whole conversion stalling until coverage is complete. And where a source requirement has no stable ID of its own, one is minted the same way each run, so re-running does not renumber everything.

### Fixed

- **`clue init` no longer writes into a skills folder you share between checkouts.** If `.claude/skills` — or `.claude`, or `.agents/skills` — is a symlink to a skills tree kept outside the repository, `init` used to follow it and install Cliewen's skills into that shared tree, quietly changing a directory you were not initializing. It now writes nothing through a symlinked directory, leaves it untouched, and tells you so on its own line (`linked .claude/skills (symlink — mirror skipped, nothing written through it)`) with a count in the summary, so an empty mirror is explained rather than mysterious. Everything the link does not block is still created, and the promise that no existing file is ever overwritten is unchanged. If you want the skills in the shared tree, install them there yourself. Reading a skill through a symlink works as before.
- **`clue validate` now reaches the same verdict on every operating system.** A skill whose file is named `SKILL.md` — the spelling Claude Code and Anthropic skills use — was found on Windows and macOS but silently ignored on a Linux CI runner, so the same commit could pass on your laptop and fail in CI, or the reverse. The validator now finds the file whatever the capitalisation, and if a directory somehow contains two spellings at once it says so instead of quietly picking one. Only a real file counts, so an unusual file with that name cannot stall the check. You do not need to rename anything.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.7.0`, or download a prebuilt binary for your platform from the release assets and verify it against `SHA256SUMS`. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.7.0 binary rejects older Cliewen skill versions as drift.

## [0.6.0] - 2026-07-24

The release where Cliewen says which of its parts are non-negotiable, and where the guide became something you can adopt from without reading the project's own documentation first.

### Changed

- **Deciding how much process a change needs is now three rules you can remember.** Nothing about meaning changes: an ordinary branch and pull request, no paperwork. Meaning is touched but not changed: still no workspace, and the pull request description is the proposal. Everything else: the full loop. Two guards sit above them — if you cannot tell which applies, take the heavier one, and if a decision or a change of meaning turns up while you work, move up immediately. The skills, the `AGENTS.md` template and the guide all state it this way now. The boundaries themselves did not move, so work that was light or full before is light or full still.
- **Quality bars are now recorded as constraints.** The separate `quality` record type and its `docs/quality/` folder are gone. A measurable bar — a coverage floor, a maximum onboarding time — is now a constraint like every other cross-cutting rule, naming where it comes from and whether a machine, an agent or a human enforces it. `clue init` no longer creates a `quality/` folder, and conversion maps coverage and quality gates to constraints. If you already have a `docs/quality/` folder it keeps validating: the type was dropped from Cliewen's own vocabulary, not from what your documentation may contain.
- **`clue validate` now accepts record types you invented.** A type the validator does not recognise is treated as yours and checked against the default lifecycle (`draft` → `active` → `retired`) instead of being rejected, so you can keep your own kinds of document under `docs/` without waiting for the tool to learn about them. Everything else still applies: required fields, unique IDs, links that resolve, a valid status. Statuses are now one default lifecycle plus a short list of types that differ for a stated reason, rather than a separate vocabulary per type.
- **Cliewen now states its core, and protects it.** Three parts carry the method: the traceable line from goal to test, the rule that a human performs the merge, and `clue validate` as a judge that gives the same verdict everywhere. Changing what any of them means always takes an explicit decision record and human acceptance — it can never ride along inside another change. Everything else is yours to extend.
- **Running Cliewen over time is documented.** The guide now says exactly what the released tool supports, how to upgrade the binary, the skills and CI together so they stay in step, and how to recover from version drift, files that initialization skipped, a failing validation, a rollback or removing Cliewen altogether — none of it by going around review. Every guide page ends with one clear next step.
- **The guide has a visual identity.** The thread-and-check logo appears in the header and on the homepage, and browsers use it as the site icon.
- **You can try Cliewen without risking a repository you care about.** The front page says who the method is for and separates the three things people conflate — Cliewen the method, `clue` the tool, and the documentation itself — before any taxonomy appears. Prebuilt binaries are now the main way to install, with a download table and short checksum and `PATH` steps. The throwaway demo now activates a criterion so you see the real "no test for this" diagnostic before you delete it again. The guide also states the boundary honestly: `clue` detects whether supported test evidence exists; whether the tests are the right ones is the review loop's job and yours. The site now loads correctly from `https://cliewen.dev/`.
- **Turning CI into a wall now has complete instructions and a proof.** The guide shows how to vendor and verify a pinned `clue` binary, require the check, protect your default branch without a bypass, and then prove to yourself that an unfinished change genuinely cannot merge. Adoption advice now starts from the smallest useful thread — one goal, one capability, one criterion, a positive and a negative test — and says when the fuller structure earns its keep and when Cliewen is the wrong tool for you.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.6.0`, or download a prebuilt binary for your platform from the release assets and verify it against `SHA256SUMS`. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.6.0 binary rejects older Cliewen skill versions as drift.

## [0.5.1] - 2026-07-22

A fix for review agents reporting problems that were not problems.

### Changed

- **A review finding now has to point at a rule it actually breaks.** The agent that reviews a change before you see it was raising findings from its own preferences. It now checks the project's recorded decisions and lifecycle rules first, which stops two recurring false alarms: treating optional human code review as if it were missing, when the required gate is the human merge, and reporting a released version's changelog section as a missing `[Unreleased]` section.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.5.1`, or download a prebuilt binary for your platform from the release assets and verify it against `SHA256SUMS`. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.5.1 binary rejects older Cliewen skill versions as drift.

## [0.5.0] - 2026-07-21

Agents now review their own work before asking you to, and Cliewen became installable without credentials.

### Changed

- **Your agent's change is challenged before it reaches you.** Once the work is committed, a second agent reviews it — on hosts that support it, in a fresh context with no memory of writing the code and nothing to defend; on other hosts, in the same context, disclosed to you as the weaker fallback. Findings go back to the implementing agent, and any real fix invalidates the pass and starts another. Only a clean review on the current commit may open the pull request. This is not a substitute for your judgement at the merge, and it is not a demand that you review the code twice: CI plus branch protection is what stops an agent skipping the gate quietly.
- **Cliewen is publicly reachable.** The repository, the v0.4.0 release assets and the guide no longer need credentials. Installing from source and downloading release binaries both work anonymously.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.5.0`, or download a prebuilt binary for your platform from the release assets and verify it against `SHA256SUMS`. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.5.0 binary rejects older Cliewen skill versions as drift.

## [0.4.0] - 2026-07-20

The big one: `clue init` puts the whole convention in place with one command, there is a public guide, and the rules agents follow got a great deal stricter about not cutting corners.

### Added

- **`clue init` — the whole convention in one command.** Run it in a new or existing repository and it creates the `docs/` structure (with folder READMEs that explain in plain language what each kind of record is and when a change updates it), an `AGENTS.md` that routes agents to it, the five agent skills (in `.agents/skills/`, mirrored to `.claude/skills/` for Claude Code), and a CI workflow that runs `clue validate` — passing with a visible warning until you vendor the pinned binary it expects, so a fresh repository is never red before its first change. Everything is embedded in the binary, so no network or checkout is needed, and `clue validate` passes on the result straight away. Running it again is safe: it regenerates the index blocks in folder READMEs and touches nothing else. It never replaces a file you already have, and it tells you what it skipped — your own `AGENTS.md` survives, and your own folder README simply gains an index.
- **Quickstart.** The README takes you from install through `clue init` to your first change and a passing validation on one page, with prerequisites stated up front and the skills linked at the point you first need them.
- **`clue scaffold` — regenerate the README index blocks and nothing else.** The index generator that `init` runs is now its own command. Run it in any Cliewen repository and the index blocks are rebuilt from what is actually in each folder: lines you wrote by hand survive as long as the files they point to do, missing entries are added, and prose outside the markers is never touched. It invents nothing — a missing folder README is reported rather than created, and a path with no `docs/` tree is an error.
- **A public guide.** A handwritten site teaches the method, the kinds of record, the change loop and the skills without sending you into the project's own documentation first. Its build fails on broken internal links, it renders diagrams inline, and it ships with a Pages workflow.
- **A front door for contributors.** Structured forms for reproducible bugs and for proposing outcomes, one contribution guide that runs from first report to human-reviewed merge, and private published routes for security vulnerabilities and conduct concerns. Proposing a goal records that someone wants it without silently changing the accepted plan; blank issues are off, so every report arrives actionable.

### Changed

- **What you review is exactly what the agent verified.** Agents now commit every edit, confirm the working tree is clean, push, and check that the pull request's head really is the commit they verified before handing it to you. Fixes after review repeat that check on the same pull request. If you asked the agent to stop locally instead, it says clearly that the work is incomplete and not mergeable, rather than implying otherwise.
- **Editorial changes stay out of Cliewen's way.** Agents now classify work before loading anything: a change that affects no behaviour, intent, evidence, decision, plan, policy or method wording gets an ordinary branch, the checks that are relevant, a pull request and your merge — with no change identity, no proposal, no full verification, no plan bookkeeping and no release note.
- **`clue validate` catches two ways a file's header goes wrong.** An invisible byte-order mark anywhere in a documentation file now fails with instructions to strip it, because it can hide the header from the parser entirely. A second complete header block at the top of a file also fails: it is the signature of a conversion that prepended a header instead of replacing one. The conversion contract now says outright that a converted file carries exactly one.
- **Cliewen's skills say which ones are Cliewen's.** Generated skills are marked, and `clue validate` applies its version and drift checks only to marked ones, so your unrelated skills can live in the same folder undisturbed. The five older Cliewen skill names that predate the marker fail with instructions to reinstall rather than being silently ignored, and `clue init` still never overwrites or deletes a skill you have.
- **Analysis keeps its evidence honest.** The analysis skill now asks agents to pin the exact revision they looked at where possible, record the conditions behind any result they reproduced, keep observed facts apart from inference and from unverified intent, and stop treating repository activity as proof of what a maintainer meant.
- **The five skills are generated from one shared source.** Their names and independent installation are unchanged, but rules that appear in several of them — decision routing, how much process a change needs, repository-local conventions, the review boundary — are now written once and composed in. Tests reject a generated file that was edited, is missing, or should not exist.
- **Pull requests open ready for review, never as drafts.** Unfinished work stays on the branch; the agent runs its checklist and only then opens the pull request, because the pull request is the review gate rather than a place to think out loud.
- **Decision records stay focused and readable years later.** The skills now keep the triggering incident, the chronology, the conversation, implementation detail and review history out of decision records. A record states what was decided and the lasting reasons for it; the story stays where stories belong — in findings, in the pull request and in Git.
- **A plan revision may travel with the change that implements it.** The default is still a separate pull request for the plan, but when implementation reveals that the plan itself was wrong, the correction may ride along if four things hold: the pull request declares the revision, a properly typed decision record backs it, the pull request asks you to approve it deliberately, and your objection reverts just the revision — leaving the milestone open — without blocking the rest of the change.
- **The guide gives newcomers a practical starting point.** It separates required from optional tooling, explains how agents maintain the documentation alongside the code, shows which decisions go in the one-line log and which earn a full record, and offers prompts for a new project, a routine change and an existing codebase — without claiming live synchronisation or cross-repository checking that does not exist.
- **The README states the current access boundary.** It explains that the repository is still private during this campaign and distinguishes installing as a collaborator from the anonymous install that comes later. Evidence gathered from a private repository stays preserved, and every rule derived from it is now written down here rather than depending on files nobody else can open.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.4.0`, or download a prebuilt binary for your platform from the release assets and verify it against `SHA256SUMS`. Update vendored Cliewen skills from this release's `.agents/skills/`; a 0.4.0 binary rejects older Cliewen skill versions as drift.

## [0.3.0] - 2026-07-17

Closes the ways an autonomous agent could follow the change loop to the letter and still avoid being reviewed. The `clue` binary is unchanged from 0.2.0; this release is the skills.

### Changed

- **An agent can no longer route around review.** The skills described the pull request and the merge without defending them, which left an agent free to stack work on unmerged changes, create merge commits locally, or push straight to `main` while appearing to comply. The rules are now stated as prohibitions: branch from the current tip of `main` and never from work nobody has accepted; take one change to its pull request before starting the next; keep review fixes on the branch under review; never merge your own pull request, never make a merge commit into `main`, never push to `main`. After opening the pull request the agent stops and waits for you. The verification checklist gained matching items, including rebasing and re-checking when someone else's change merges first. Team parallelism is untouched: any number of changes can be in flight, each branched from `main` with its own pull request.
- **A merged pull request is acceptance, not permission to continue.** When you say a pull request merged, the agent no longer starts the next task on its own. It tells you where the plan stands and what the next step is about — in plain language, not just record IDs — and asks whether to start it. If nothing is left in the plan, it says so and asks what you want next.
- **"Finish the change" can never be one of the change's own tasks.** Finishing requires every task to be ticked or explicitly dropped with a reason, so a task that stands for finishing could only be ticked untruthfully or left blocking itself. Agents are now forbidden to write one.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.3.0`, or download a prebuilt binary for your platform from the release assets (checksums in `SHA256SUMS`). While the repo is private, `go install` needs `GOPRIVATE=github.com/cliewen` and git authentication for github.com; `gh release download` authenticates through `gh auth login`. Update the vendored skills to this release's `.agents/skills/` — the binary fails validation against 0.2.0 skills (drift check).

## [0.2.0] - 2026-07-15

Ceremony becomes proportionate: small changes stop paying for machinery they do not need, and cheap decisions stop being written as if they were expensive.

### Added

- **A lighter tier for changes that decide nothing.** A typo fix, a clearer paragraph, a dependency bump, a pure refactor or CI plumbing no longer needs a workspace of its own: branch, commit, and open a pull request whose description is the proposal. The moment a decision, an open question or a change to an acceptance criterion appears, it moves up to the full loop. The `clue-delta` skill carries the test for which applies; `clue-verify` starts by checking the answer was right.
- **A decision log for cheap decisions.** Full decision records are now reserved for decisions that would be expensive to undo. Everything else is a dated row in `docs/decisions/log.md`. The test is simply whether reversing it later would be cheap and local. `clue validate` checks the new log.
- **Two kinds of decision record, named for what they are about.** ADR keeps its industry meaning — the structure of the software and the format of the documentation, nothing else. Expensive decisions about how the project itself works get their own series, PDR, using the same template and the same approval rules. A decision that simply adopts a well-known practice cites it instead of re-arguing it. Records that were filed under the wrong kind were renamed.
- **Rules that lived only in prose are now records.** Each one names where it comes from and who enforces it — a machine, an agent or a human. `clue validate` requires both, checks the vocabulary, and reports how many rules are still waiting on an agent rather than a machine check, so the backlog of not-yet-automated rules is visible instead of implied. Each carries the trigger that would promote it.

### Changed

- **Merging makes a decision binding; approval signs it.** Merging a pull request puts the decision records it introduces into force immediately — no approval ritual blocks shipping. A record is marked approved only when a human explicitly approves it; each approver is recorded, approvals accumulate, and the acceptance date is the first one. The count of unapproved records now honestly means "in force, but nobody has endorsed the reasoning".
- **Release pages come from this file.** Each GitHub release body is the matching section of `CHANGELOG.md`, written for readers rather than generated from a list of pull requests.
- **The skills no longer assume they are in this repository.** Your own conventions live in your `AGENTS.md`, which may add to the method but never override it; a conflict between the two is raised as an open question instead of being resolved silently. The conversion mapping for OpenSpec moved into its own file under the same skill, and the skills no longer cite this project's internal document IDs — every rule is stated in full where you read it.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.2.0`, or download a prebuilt binary for your platform from the release assets (checksums in `SHA256SUMS`). While the repo is private, `go install` needs `GOPRIVATE=github.com/cliewen` and git authentication for github.com; `gh release download` authenticates through `gh auth login`. Update the vendored skills to this release's `.agents/skills/` — the binary fails validation against 0.1.0 skills (drift check).

## [0.1.0] - 2026-07-13

The first release of `clue`, a command-line checker for the Cliewen method. It keeps a project's documentation — goals, plans, capabilities, decisions — and its agent skills consistent, traceable and versioned.

### Added

- **`clue validate`** checks the documentation: required header fields, IDs that are unique, a valid status, links that resolve, folder READMEs and their generated indexes, where each record came from, and whether every acceptance criterion has a test that references it.
- **`clue version`** reports which release the binary was built from; a build from untagged source says `dev`.
- **Versioned skills.** Every agent skill declares its version, and `validate` fails when the skills disagree with each other or with the binary's release.

### Install

`go install github.com/cliewen/cliewen/cmd/clue@v0.1.0`, or download a prebuilt binary for your platform from the release assets (checksums in `SHA256SUMS`). While the repo is private, `go install` needs `GOPRIVATE=github.com/cliewen` and git authentication for github.com; `gh release download` authenticates through `gh auth login`.
