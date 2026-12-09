---
id: CH-219-open-questions
type: open-questions
title: Open questions for CI inspection and acceptance workflow exercises
status: open
links: [CH-219]
---

# Open questions for CI inspection and acceptance workflow exercises

## Read-only observations

On 2026-12-09, GitHub reported `cliewen/cliewen` `main` as unprotected, returned an explicit disabled response for classic branch protection, and listed no active branch rules. This repository uses local acceptance. GitHub reported `github/docs` `main` as protected and exposed an active status-check rule with an app-bound check. Classic protection returned a generic 404, and the active ruleset details omitted the bypass actor list. The visible rule establishes that the expected check was observed, while classic protection and bypass remain unknown in that snapshot.

## Boundary for the first implementation

Follow the [OpenSpec edition's inspection behavior](https://github.com/cliewen-openspec/cliewen-openspec/blob/20f614efbc1663d6b21c10207a775afa05394ffb/src/ci-inspection.ts) where the effects are equivalent. Confirm the repository and branch, consult both policy sources, and interpret missing checks only after the relevant reads complete. Keep observation and bypass visibility distinct. Limit the first implementation to GitHub.com and status-check requirements. The [branch rules API](https://docs.github.com/en/rest/repos/rules#get-rules-for-a-branch) describes active rules and pagination. The [classic protection API](https://docs.github.com/en/rest/branches/branch-protection#get-branch-protection) has a separate read permission, so a generic 404 on a protected branch leaves that source unknown. No maintainer decision is pending.

## Controlled responses

The focused Go tests assess JSON and HTTP statuses without sending requests. They cover complete two-source responses, a corroborated unprotected branch, incomplete or malformed policies, and contradictory branch metadata. The first run exposed that classic protection and effective rules use different names for their app IDs. The evaluator now reads both formats, and both app-bound matches pass. Tests also confirm that missing ruleset details leave bypass visibility unknown while a check observed in the effective rules stays visible. Target confirmation and the collection of response pages remain responsibilities of the future GitHub adapter.
