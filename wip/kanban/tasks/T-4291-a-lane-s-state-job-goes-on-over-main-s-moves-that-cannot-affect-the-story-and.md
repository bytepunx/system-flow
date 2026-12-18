---
id: T-4291
type: task
nature: feature
title: A lane's state job goes on over main's moves that cannot affect the story, and restarts at main's new head on any other, journalled as a revalidation
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:20:20Z
updated: 2026-12-18T00:20:20Z
transitions: []
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go]
after: [T-4290]
---
# T-4291 A lane's state job goes on over main's moves that cannot affect the story, and restarts at main's new head on any other, journalled as a revalidation

## Work

- Today the state job never looks at main: it notices a moved branch only while a cluster step waits (`movedOff`, ADR-0358 §3). For the lane, record main's head when the job's rebase runs, and at each step's end and at each poll compare main's head with it.
- Main's move counts only when a path it brought in, from the recorded head to main's, is outside every folder flai writes and the branch does not change (`verify.MainPathsSince` with `storygit.FlaiFolders`, ADR-0342 §4), and overlaps the story's change set by ADR-0303's rule (`verify.OverlappingPaths`). Reuse those functions; copy no rule.
- A move that does not count changes nothing: the job goes on, and the landing (T-4290) lands over it.
- A move that counts ends the job `stopped` with the outcome `main moved`, naming the two heads and up to three overlapping paths. It sends nothing back and opens no thread. The next look starts a new job for the same entry at main's new head, as `entryHadJob` lets a `head moved` job run again. Journal `lane.restarted` with the story, the job, why, and the paths.
- No state that is not a lane gains this check.
- In `statejob_test.go`, show a job that goes on over a `wip`-only commit, a digest entry, an issue file, and a change to a package the story neither changes nor imports; and one that restarts over a change to a file in its change set, journalled once.

This task waits for T-4290: both change `settle` and the job's steps in `statejob.go`.

## Done when

- `flai test flai/internal/serve` passes.
- The existing state job tests pass unchanged.

## Notes
