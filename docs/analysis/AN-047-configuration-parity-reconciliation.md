---
id: AN-047
type: analysis
status: active
links: [P-026, CAP-001, CAP-002, CAP-007, CAP-009, CAP-010, CAP-012]
title: Reconcile configuration and workflow choices across both editions
---

# Reconcile configuration and workflow choices across both editions

This reconciles each row of the [configuration inventory](AN-039-configuration-parity-and-human-controls.md) with the Cliewen commands and workflow on the CI inspection branch at `8b0c28f`. The comparison source is the [Cliewen for OpenSpec 0.8.2 configuration reference](https://github.com/cliewen-openspec/cliewen-openspec/blob/20f614efbc1663d6b21c10207a775afa05394ffb/docs/configuration.md). Project settings can be compared by their effect. Copying names alone can change what work the project expects or suggest an acceptance step has been satisfied.

| Inventory entry | Cliewen equivalent and difference |
|---|---|
| Solo and Team profiles | `clue profile solo` and `clue profile team` preview effective acceptance policy, allocation, and settings writes. `--apply` saves the profile. Cliewen recommends local acceptance for Solo and PR acceptance for Team, subject to a separate policy decision. Configure Git ID coordination with `clue id coordinate` when contributors allocate concurrently. |
| `ciInspection` | `clue ci inspect` takes the repository, optional branch, and expected check names and app IDs as command arguments. It covers GitHub.com and produces an advisory report. Invoke it when needed. There is no persistent `ciInspection` key or network-dependent corpus gate. |
| `documentationChecks`, `docsRoot` | `clue docs check` supports literal roots and exclusions, metadata rules, and `off`, `advisory`, or `enforce` for links, metadata and Mermaid. An empty root selects `docs`, and Mermaid defaults to `off`. Supply a compatible parser explicitly to check Mermaid. The mandatory corpus retains its standard `docs/` tree. |
| `contextSelection`, `readiness` | Cliewen uses `guided` selection with an eight-file default and advisory readiness threshold 3, matching the OpenSpec defaults. `clue planning` takes explicit sources and scores. `clue context` continues to read the governing artifact graph. A material unresolved human decision still pauses the affected work. |
| `review.maxRounds`, `features.review` | There is no corresponding YAML group or switch. The tracked workflow requires final review of the exact candidate, with a default limit of five passes and a repository override in `AGENTS.md`. Separate proposal intent review is available through `clue intent-review`. The maintainer decides acceptance and can authorize further passes if blocking findings remain. |
| `learnings`, `writing.humanizer`, `releaseNotes` | Lessons default off. Enable them and pass `--lesson` to read a suitable existing design or operations file. Cliewen does not use a separate lessons directory setting. Humanizer and optional release-note review default to `auto`; a release-note path selects an existing repository-relative destination. Required release notes still follow repository rules. |
| `features.documentation`, `features.decisions`, `features.mermaid`, `features.planning` | All four default on and govern optional work. Required artifacts, decision records and evidence remain governed by the corpus and acceptance rules. Mermaid authoring guidance and the optional parser check have independent controls. |
| `features.evidence`, `evidence.report` | `clue evidence assess` is an explicit opt-in. The selected Git commit declares the expected scope, and `--report` supplies each input file. The reference manifest continues to govern executable attribution and freshness in corpus validation. The assessment requires no global disable switch or single configured report path. |
| `ac.capabilities`, `ac.padding` | A criteria file declares `ac-prefix`, and the repository's ledger allocates by namespace. New allocations use at least three digits. Historic spellings and reservations are preserved. Cliewen does not import the OpenSpec registry or configure padding through application settings. |
| `testing.placement`, `testing.quality`, `testing.lifecycle`, `testing.types` | Use task-level or grouped verification in the task list, and apply case counts and assertion exercises through the project's tools and review. Declared proof classes, positive and negative references, and retirement remain governed by the corpus rules. The [testing settings comparison](AN-044-testing-settings-parity.md) maps the individual defaults and explains where adopting OpenSpec's configurable behavior would change proof obligations. |

## Workflow choices

Local acceptance checks the committed candidate and base before executing a human decision through an interactive prompt or an approval record. PR acceptance relies on the maintainer's merge commit after review and CI. A policy change follows the policy on the accepted base. The [acceptance exercises](AN-046-local-and-pr-acceptance-exercises.md) established those boundaries and identified the difference between a green hosted job and an executed validation step. The CI inspector reports visible requirements and limitations. Projects still need to demonstrate that a failed check blocks merging under their own host settings.

Both editions can use existing product context, investigate a material gap, and choose a prototype when it can answer a consequential question. Cliewen carries those practices through the plan and proposal workflow, and preserves lessons in the relevant design or operations guidance. OpenSpec's archive-session hook and schema-management choices are specific to OpenSpec. Cliewen incorporates completed work into the permanent corpus before acceptance and retains the proposal in Git history. Neither the local acceptance command nor a hosted check decides whether a human observation is adequate.

The public guide documents [effective project settings](../../guide/operations.md#choose-project-settings), [execution assessment](../../guide/acceptance-evidence.md#compare-results-from-several-test-runs), and [read-only host inspection](../../guide/ci-wall.md#inspect-expected-status-checks). The reconciliation identifies workflow equivalents and deliberate differences. It does not require the editions to share a configuration file or acceptance mechanism.
