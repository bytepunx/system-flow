---
id: T-4085
type: task
nature: improvement
title: Close I-0474 with what fixed it
status: backlog
parent: S-0961
owner: alex
created: 2026-12-14T20:34:48Z
updated: 2026-12-14T20:34:48Z
transitions: []
stream: S-0961
tags: [issues]
touches: [design/issues/I-0474-flai-serve-asks-for-rebase-and-resolve-of-a-story-in-review-that-an-open-thread.md, design/issues/summary.md]
after: [T-4082, T-4084]
---
# T-4085 Close I-0474 with what fixed it

## Work

Run `flai issue close I-0474 --reason` in the story's worktree, saying that flai serve's own rebase and resolve now skips a story in review an open thread holds, and asks once at main's head after the thread is resolved, naming the ADR and the test T-4082 added.

It waits for T-4082 and T-4084: the reason names the fix and the documents that record it.

## Done when

- I-0474 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` passes.

## Notes
