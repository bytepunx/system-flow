---
id: I-0529
title: flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-24T06:23:45Z
last_reported: 2026-12-24T06:23:45Z
updated: 2027-01-02T08:59:31Z
---

# I-0529 flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test

## Description
flai guard refuses a sub-agent's sh run of an untracked script that holds git commands, read-only ones and git in a temporary folder too, so a task sub-agent cannot run its own new script or its test

## Instances

### 2026-12-24T06:23:45Z
Story: S-0128.
Project: authstar (its I-0108, transferred by S-0128). Under a sub-agent's rules flai guard reads a script named to a shell (ADR-0361) and refuses each git command in it not on its read list; only a script git tracks under scripts/ passes unread. A task sub-agent's new script is untracked and it may not git add it, so sh of the script and of its test is refused even when the git commands are read-only (git for-each-ref, git cherry, git merge-file to stdout) or run in a mktemp repository (git init in a test). Seen in authstar on S-0108's T-0447, S-0115's T-0491 (git show main:<path>, which git.md prescribes to show a test fails without the change), S-0141's T-0590 and T-0591, and S-0128's T-0539 (sh of a test sourcing a copy of main's library from bin/). Each time the sub-agent handed back untested work and the story's agent ran the test, once finding a bug the sub-agent would have caught. flai 1.135.5's guard --help still describes the refusal. authstar mitigates it by having its scripts tier find every scripts/*.test.sh and test-*.sh, so a sub-agent runs a new test with flai test, which the guard passes. A fix might let a sub-agent run, unread or as read, a script under its task's touches, or add read-only git commands and git run inside a temporary folder to the read list.

## Remediation

Story S-1171 remediates this issue, created from it at 2027-01-02T08:59:31Z.
