---
id: CH-213-tasks
type: tasks
title: Plan Cliewen configuration parity
status: open
links: [CH-213]
---

# Plan Cliewen configuration parity

- [x] Inventory settings and existing human controls in the proposal.
- [x] Record the owner's decision to preserve current acceptance requirements and configure optional steps.
- [x] Write the prioritized plan, including exit criteria for setup, review, planning, documentation, evidence, and CI.
- [ ] Complete the setting and human-control map with exact decision and resumption behavior before designing the setup profile.
- [x] Add and test the read-only Solo and Team preview for existing and new projects (AC-254).
- [x] Validate and save the selected profile. Document how to choose acceptance and identity recommendations separately (AC-255).
- [x] Rehearse a versioned upgrade from 0.33.1 with existing acceptance requirements.

A Windows upgrade trial started from a repository initialized and migrated by 0.33.1 with PR acceptance on a custom branch and Git ID coordination. Candidate migration converged. The acceptance policy, coordination file, and ledger hashes matched before and after migration and profile application. Reapplying the profile was a no-op. A second rehearsal generated the 0.34.0 skill bundle in an isolated checkout. Migration updated twelve skill entry points and the CI caller, then returned an empty preview. The saved profile, acceptance policy, coordination file, and ledger kept their original hashes. The fixture still has scaffolded architecture and design placeholders. The release tag and publication remain pending.
