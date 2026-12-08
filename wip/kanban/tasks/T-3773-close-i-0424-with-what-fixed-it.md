---
id: T-3773
type: task
nature: remediation
title: Close I-0424 with what fixed it
status: done
parent: S-0889
owner: alex
created: 2026-12-08T08:58:36Z
updated: 2026-12-08T10:49:07Z
transitions:
  - to: ready
    at: 2026-12-08T10:47:46Z
    by: agent-S-0889
  - to: in-progress
    at: 2026-12-08T10:47:46Z
    by: agent-S-0889
  - to: done
    at: 2026-12-08T10:49:07Z
    by: agent-S-0889
stream: S-0889
tags: [close-out, issues]
touches: [design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md, design/issues/summary.md]
after: [T-3769]
usage:
  source: log
  seconds: 81
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 23
      output: 7035
      cache_read: 1647414
      cache_write: 67405
      cost: 0.8791
---
# T-3773 Close I-0424 with what fixed it

## Work

Close the issue once the fix is built. It waits for T-3769, whose refusal and test are what the reason names.

Run `flai issue close I-0424 --reason "<reason>"` in the story's worktree. The reason names the refusal in `storygit.Sync`, the job variable that exempts the job's own sync, the test that reproduces the instance of S-0813, and the ADR when T-3771 has written it. flai writes the issue file and regenerates `design/issues/summary.md`.

## Done when

- I-0424 is closed with a reason that says what fixed it.
- `design/issues/summary.md` no longer lists it as open.

## Notes
