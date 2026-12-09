---
id: AN-046
type: analysis
status: active
links: [P-026, CAP-012, CAP-002]
title: Local acceptance and GitHub pull-request acceptance exercises
---

# Local acceptance and GitHub pull-request acceptance exercises

This exercise checks whether the chosen acceptance policy leads to the expected integration boundary and distinguishes a CI result from a host requirement. On 2026-12-09, prepared Windows checkouts used the Cliewen CLI built from `921c027cf914f5903e2121f33724639fc77fd81b`, Git for Windows Bash, and read-only GitHub access. The local exercises used disposable clones with exact committed inputs. The GitHub exercise read the original hosted events and job steps.

## Local acceptance

The recorded human approval of the [execution reporting change](AN-045-execution-report-adopter-trials.md) binds candidate `d1752c2b59f79ce8a1fc43d49487d4cb6b29071f` to base `33312414047df6234ff624065efea9a1e1db683a`. The base explicitly used local acceptance on `main`. In an isolated checkout of that base, `clue accept` with the original approval and `--check` passed and left the checkout clean at the same commit. The original local merge `de3c3c89d6374cedee68d3c357cd0ff5834680ad` has the base and candidate as its ordered parents, the exact candidate tree, and the approval record in its merge message. The exercise inspected that original acceptance and replayed its preflight. It made no second merge.

## Pull-request acceptance

The [source repository's coordinated switch to local acceptance](https://github.com/cliewen/cliewen/pull/263) provides a historical PR exercise. Its accepted base `d8bdef70155a66d03ee07955809d6899d860f9d0` explicitly required PR acceptance on `main`, even though the PR candidate `a143231d8071e92e6ba14f8669b99fe1d31000c9` selected local acceptance for subsequent work. In a disposable checkout of that base, `clue accept --check` refused local acceptance and left the branch untouched.

GitHub recorded the PR becoming ready at 20:01:58 UTC on 2026-10-09. Its repository-owned CI ran the digest-before-merge corpus step successfully against the same PR head before the maintainer merged at 20:03:40 UTC. The green reusable validation job skipped its strict corpus step, so the repository-owned job supplies the evidence for the strict check. The resulting merge `42567949e987876e8fda897d34f7a9b7e25d9d7e` retained the ordered base and PR-head parents and the exact candidate tree. [Repository-owned CI job](https://github.com/cliewen/cliewen/actions/runs/37984241406/job/114002096778) · [Reusable validation job](https://github.com/cliewen/cliewen/actions/runs/37984242058/job/114002107452)

The exercise also ran the current reusable workflow's validation shell step locally with both values of its draft input. The open proposal revision `f51959718e1a060eefaa6da7db8f410e5e1e55a5` passed in draft mode and failed against the exact same tree in ready mode because the transient workspace was present. The completed revision `d1752c2b59f79ce8a1fc43d49487d4cb6b29071f` passed in ready mode. These runs exercise the condition and judge; they do not depend on a hosted workflow dispatch.

## Enforcement observed

The historical PR shows the ready event, executed CI step, and maintainer merge. It does not show whether a failing status check would have blocked that merge. GitHub currently reports `cliewen/cliewen` `main` as unprotected with no effective rules. The exercise did not create an intentionally failing hosted PR or change host policy. The public guide should therefore distinguish a successful CI job, a strict step that ran, and a required check whose enforcement has been tested. [Existing GitHub CI wall guidance](../../guide/ci-wall.md)
