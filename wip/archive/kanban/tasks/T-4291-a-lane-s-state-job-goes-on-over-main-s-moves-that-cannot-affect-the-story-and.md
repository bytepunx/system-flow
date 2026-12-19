---
id: T-4291
type: task
nature: feature
title: A lane's state job goes on over main's moves that cannot affect the story, and restarts at main's new head on any other, journalled as a revalidation
status: done
parent: S-1012
owner: alex
created: 2026-12-18T00:20:20Z
updated: 2026-12-19T00:33:26Z
transitions:
  - to: ready
    at: 2026-12-19T00:08:40Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-19T00:08:40Z
    by: agent-S-1012
  - to: done
    at: 2026-12-19T00:33:26Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/verify/behindmain.go, flai/internal/closeout/closeout.go, flai/internal/preview/accept.go]
after: [T-4290]
usage:
  source: log
  seconds: 1486
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 269
      output: 46601
      cache_read: 8218694
      cache_write: 672938
      cost: 6.1554
---
# T-4291 A lane's state job goes on over main's moves that cannot affect the story, and restarts at main's new head on any other, journalled as a revalidation

## Work

ADR-0394 choice 6.

- Today the state job never looks at main: it notices a moved branch only while a cluster step waits (`movedOff`, ADR-0358 §3). For the lane, record the commit of main the job's rebase ran over. At each step's end and at each poll, judge main's move since that commit. The commit does not move with each look, as ADR-0282 §3 says of a batch, so a later move that overlaps still counts.
- Judge it with the gate's own function, `verify.BehindMainWhen` in `flai/internal/verify/behindmain.go`. S-1010 shared it with the auto-resolve trigger (ADR-0395). It leaves out main's paths under `storygit.FlaiFolders` that the branch does not change (ADR-0342 §4), and keeps those that overlap the story's change set by ADR-0303's rule. Copy no rule. If its signature cannot take the job's base and head, extend it in `behindmain.go` and widen this task's touches to it.
- A move that does not count changes nothing: the job goes on, and the landing (T-4290) lands over it.
- A move that counts ends the job `stopped`, with the outcome `main moved`, naming the two heads and up to three overlapping paths. It sends nothing back, opens no thread, and keeps the approval. The next look starts a new job for the same entry at main's new head, as `entryHadJob` lets a `head moved` job run again. Journal `lane.restarted` with the story, the job, why, and the paths: a revalidation.
- No state that is not a lane gains this check.
- In `statejob_test.go`, show a job that goes on over each of these: a `wip`-only commit, a digest entry, an issue file, and a change to a package the story neither changes nor imports. Show one that restarts over a change to a file in its change set, journalled once.

This task waits for T-4290: both change `settle` and the job's steps in `statejob.go`.

## Done when

- `flai test flai/internal/serve` passes.
- The existing state job tests pass unchanged.

## Notes
