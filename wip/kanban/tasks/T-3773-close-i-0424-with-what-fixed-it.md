---
id: T-3773
type: task
nature: remediation
title: Close I-0424 with what fixed it
status: backlog
parent: S-0889
owner: alex
created: 2026-12-08T08:58:36Z
updated: 2026-12-08T08:58:40Z
transitions: []
stream: S-0889
tags: [close-out, issues]
touches: [design/issues/I-0424-flai-stream-sync-rebases-a-story-s-branch-under-its-own-running-close-out-job.md, design/issues/summary.md]
after: [T-3769]
---
# T-3773 Close I-0424 with what fixed it

## Work

Close the issue once the fix is built. It waits for T-3769, whose refusal and test are what the reason names.

Run `flai issue close I-0424 --reason "<reason>"` in the story's worktree. The reason names the refusal in `storygit.Sync`, the job variable that exempts the job's own sync, the test that reproduces the instance of S-0813, and the ADR when T-3771 has written it. flai writes the issue file and regenerates `design/issues/summary.md`.

## Done when

- I-0424 is closed with a reason that says what fixed it.
- `design/issues/summary.md` no longer lists it as open.

## Notes
