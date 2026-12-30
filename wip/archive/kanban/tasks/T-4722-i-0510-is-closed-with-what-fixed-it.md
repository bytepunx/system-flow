---
id: T-4722
type: task
nature: remediation
title: I-0510 is closed with what fixed it
status: done
parent: S-1095
owner: alex
created: 2026-12-30T12:57:27Z
updated: 2026-12-30T13:38:05Z
transitions:
  - to: ready
    at: 2026-12-30T13:37:58Z
    by: agent-S-1095
  - to: in-progress
    at: 2026-12-30T13:37:59Z
    by: agent-S-1095
  - to: done
    at: 2026-12-30T13:38:05Z
    by: agent-S-1095
stream: S-1095
tags: [docs]
touches: [design/issues/I-0510-a-template-upgrade-session-cuts-its-branch-from-the-main-checkout-s-head-not.md, design/issues/summary.md]
after: [T-4720]
usage:
  source: log
  seconds: 6
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 11
      output: 365
      cache_read: 52696
      cache_write: 3376
      cost: 0.0446
---
# T-4722 I-0510 is closed with what fixed it

## Work

After T-4720, which is the fix the reason names. It shares no file with the documents' task, so the two can run together.

In the story's worktree, close the issue with `flai issue close I-0510 --reason "<what fixed it>"`. The reason names both faults and what start and finish do now. It also says what stays open elsewhere: the dashboard still has no way to put a main checkout back on main, and an acceptance or a sync still takes the branch checked out as main. Both are I-0490's, which S-1096 remediates.

## Done when

- I-0510 is closed with that reason, and `design/issues/summary.md`, written by flai, no longer lists it as open.
- `flai check --strict` is clean for the story.

## Notes
