---
id: T-4757
type: task
nature: remediation
title: I-0520 is closed with what fixed it
status: done
parent: S-1102
owner: alex
created: 2026-12-30T13:38:53Z
updated: 2026-12-31T13:03:38Z
transitions:
  - to: ready
    at: 2026-12-31T13:03:29Z
    by: agent-S-1102
  - to: in-progress
    at: 2026-12-31T13:03:29Z
    by: agent-S-1102
  - to: done
    at: 2026-12-31T13:03:38Z
    by: agent-S-1102
stream: S-1102
tags: [cli]
touches: [design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md]
after: [T-4752, T-4753, T-4754, T-4755]
usage:
  source: log
  seconds: 9
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 9
      output: 1163
      cache_read: 106186
      cache_write: 15035
      cost: 0.1279
---
# T-4757 I-0520 is closed with what fixed it

## Work

Waits for the four code tasks, which fix what the issue describes.

- In the story's worktree, run `flai issue close I-0520 --reason "<what fixed it>"`. The reason names, for each of the three cases and for the lost edit, the task that settled it and its test, and T-4752's ADR.

## Done when

- I-0520 is `closed` with that reason, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` passes on the changed files.

## Notes
