---
id: T-4757
type: task
nature: remediation
title: I-0520 is closed with what fixed it
status: backlog
parent: S-1102
owner: alex
created: 2026-12-30T13:38:53Z
updated: 2026-12-30T13:38:53Z
transitions: []
stream: S-1102
tags: [cli]
touches: [design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md]
after: [T-4752, T-4753, T-4754, T-4755]
---
# T-4757 I-0520 is closed with what fixed it

## Work

Waits for the four code tasks, which fix what the issue describes.

- In the story's worktree, run `flai issue close I-0520 --reason "<what fixed it>"`. The reason names, for each of the three cases and for the lost edit, the task that settled it and its test, and T-4752's ADR.

## Done when

- I-0520 is `closed` with that reason, and `design/issues/summary.md` no longer lists it as open.
- `flai check --strict` passes on the changed files.

## Notes
