---
id: T-3680
type: task
nature: improvement
title: Close I-0432 with the reason that the built-in shared set and the task-close notice fixed it
status: done
parent: S-0863
owner: alex
created: 2026-11-29T08:52:34Z
updated: 2026-11-29T09:29:26Z
transitions:
  - to: ready
    at: 2026-11-29T08:54:43Z
    by: agent-S-0863
  - to: in-progress
    at: 2026-11-29T09:29:16Z
    by: agent-S-0863
  - to: done
    at: 2026-11-29T09:29:26Z
    by: agent-S-0863
stream: S-0863
tags: [issues]
touches: [design/issues/I-0432-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md, design/issues/summary.md]
after: [T-3678, T-3679]
usage:
  source: log
  seconds: 7
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 4
      output: 48
      cache_read: 622294
      cache_write: 1128
      cost: 0.2423
---
# T-3680 Close I-0432 with the reason that the built-in shared set and the task-close notice fixed it

## Work

Run `flai issue close I-0432 --reason "<reason>"` in the story's worktree. The reason names the ADR T-3677 wrote and says what fixed it: flai's built-in shared set, the issues folder and the ADR index, clears every overlap, hold, and grown-claim message there whatever `claims.shared` says, and the task-close notice leaves out issue files. Tick both criteria of S-0863 once their tests pass.

It waits for T-3678 and T-3679: the issue closes only once both fixes are in and their tests pass.

## Done when

- I-0432 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- Both criteria of S-0863 are ticked.

## Notes
