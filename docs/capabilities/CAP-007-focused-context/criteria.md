---
id: CAP-007-criteria
type: criteria
status: active
links: [CAP-007, ADR-056]
title: Acceptance criteria for CAP-007
---

```gherkin
Feature: Focused corpus context

  @AC-053 @retired
  Scenario: One identity yields its deterministic transitive dependency slice
    Test-type: Unit
    Given an artifact that links another artifact which links a third, plus an unrelated artifact
    When the user runs "clue context <id>"
    Then it emits the starting artifact first and each transitively linked artifact exactly once with its ID, repository-relative path, and complete markdown content
    And artifacts at the same traversal depth are ordered by repository-relative path
    And an acceptance-criterion or milestone ID starts from the artifact that declares it
    But an unknown or ambiguously declared ID exits non-zero, names the ID, and emits no artifact content

  @AC-133
  Scenario: A slice stops at a stated depth and names what the bound held back
    Test-type: Unit
    Given an artifact that links another artifact which links a third, plus an unrelated artifact
    When the user runs "clue context <id>"
    Then it emits the starting artifact and the artifacts it links directly, each exactly once with its ID, repository-relative path, and complete markdown content
    And artifacts at the same traversal depth are ordered by repository-relative path
    And it names every artifact one hop beyond the bound and counts those further out
    And an acceptance-criterion or milestone ID starts from the artifact that declares it
    And a stated depth widens the slice, with "all" following every outgoing edge to exhaustion and holding nothing back
    But an unfollowed edge leaving an artifact the slice did not include is not reported, and an unknown or ambiguously declared ID exits non-zero, names the ID, and emits no artifact content

  @AC-259
  Scenario: Inspect and use optional planning and readiness settings
    Test-type: Unit
    Given a repository with omitted or explicit planning settings
    When the operator reads effective settings, assesses readiness, or saves a setup profile
    Then valid settings supply documented defaults, honor opt-outs and survive profile writes
    And a low readiness score is advisory
    But malformed or unsupported settings fail without changing the saved configuration

  @AC-260
  Scenario: Select supplemental project context and guidance
    Test-type: Unit
    Given explicit supplemental Markdown paths and a selected lesson
    When the operator requests reads under the effective planning settings
    Then the command emits eligible distinct sources within the configured budget and the opt-in lesson from its existing home
    But off, excluded, unsafe and over-budget sources are withheld with a reason
```
