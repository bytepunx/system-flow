---
id: T-4766
type: task
nature: remediation
title: flai serve takes close-out requests in a loop of their own, so a long look at the lane holds none up
status: done
parent: S-1105
owner: alex
created: 2026-12-30T15:17:12Z
updated: 2026-12-31T18:24:25Z
transitions:
  - to: ready
    at: 2026-12-31T18:03:39Z
    by: system-flow
  - to: in-progress
    at: 2026-12-31T18:03:39Z
    by: system-flow
  - to: done
    at: 2026-12-31T18:24:25Z
    by: agent-S-1105
stream: S-1105
tags: [cli]
touches: [flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/lane_land.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/jobwait.go, flai/internal/serve/jobwait_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/suites_e2e_test.go]
usage:
  source: log
  seconds: 1246
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 1401
      output: 47772
      cache_read: 5349584
      cache_write: 440519
      cost: 4.8476
    - model: claude-sonnet-5-6
      input: 33
      output: 23047
      cache_read: 1902253
      cache_write: 279903
      cost: 1.1205
---
# T-4766 flai serve takes close-out requests in a loop of their own, so a long look at the lane holds none up

## Work

Waits for no task. It shares no file with the task on the refusal's words, so the two run together.

`verifyPass.look` in `flai/internal/serve/verifyjob.go` takes requests last, after `lookStates`, `lookBehind`, `lookLane`, `lookLanding`, and `watchWaits`, all in one loop. `lookLane` runs the landing's preflight in that loop, and while the preflight holds the lane it runs again at each look. When that takes longer than the ten seconds `closeout.Ask` waits, the asker withdraws its request before the pass reaches it.

1. Write the test that reproduces I-0572 first: a preflight that blocks, and a request asked meanwhile that must be taken and answered.
2. Take the requests in a loop of their own, every second, as `klusterPass.start` does with `takeRequests`: `putBack`, then each request. The other looks keep their loop.
3. End the jobs an earlier flai serve left (`sweep`) before either loop does anything else.
4. Keep what the single loop gave for free:
   - `track` refuses a story that already has a job, so a state job, a landing, a landing's sync, and a requested job never start side by side in one worktree. Each caller handles that refusal apart from the drain's.
   - Between the rename to `S-nnnn.taken.json` and the job's record, the story still counts as asked for, so `lookLane`, `lookStates`, and `landSyncPass` leave it alone.
   - `lookLane` checks a story again for `rebase_unsettled` after the preflight, just before it moves it, since a rebase and resolve may have started while the preflight ran.

Before changing the code, read flai serve's log for 2026-12-29 between 02:26 and 06:21 UTC, where it is readable, and record in the narrative how long a look took. If it shows another cause, say so on the plan's thread first.

## Done when

- A test shows a request taken and answered while the lane's preflight blocks, and it fails without the change.
- Tests cover the failure paths: a request for a story whose state job or landing's sync runs is refused with its reason; a state job does not start beside a requested job; a story whose rebase and resolve starts during the preflight is not pulled into the lane; a request made before the jobs of an earlier flai serve are ended waits for that; and a request held by the drain is still put back once it lifts.
- Both loops end with the pass's context, and the pass's group waits for them.
- `flai test race`, or the changed packages under `-race`, passes, since the change is to concurrent code.

## Notes
