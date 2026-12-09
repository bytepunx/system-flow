---
id: T-3897
type: task
nature: improvement
title: Record in an ADR that flai serve tells the dashboard when a state's runs job starts and the review page re-reads its job then
status: done
parent: S-0910
owner: alex
created: 2026-12-09T05:08:48Z
updated: 2026-12-09T17:05:17Z
transitions:
  - to: ready
    at: 2026-12-09T17:04:14Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T17:04:15Z
    by: system-flow
  - to: done
    at: 2026-12-09T17:05:17Z
    by: agent-S-0910
stream: S-0910
tags: [flai, flaiover, adr]
touches: [design/adrs/README.md, design/adrs/0355-flai-serve-tells-the-dashboard-when-a-state-s-runs-job-starts-and-the-review.md]
usage:
  source: log
  seconds: 62
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 10
      output: 1373
      cache_read: 1219325
      cache_write: 15796
      cost: 0.3778
---
# T-3897 Record in an ADR that flai serve tells the dashboard when a state's runs job starts and the review page re-reads its job then

## Work

Propose the fix for I-0421 from its one instance (S-0814, T-3485) and record it with `flai adr new`, accepted, in the story's branch.

What the instance and the code show:

- `flaiover/src/lib/components/Review.svelte` reads `resolve.status` in `load()`, run by its `$effect` on `id`, and polls (`followResolve`, every 2 s) only once a job is known. It subscribes to nothing in `$lib/events`.
- flai serve records a state's `runs` job in `startState` (`flai/internal/serve/statejob.go`), at the next `lookStates` pass, up to about 10 s after the story enters the state, and sends no notification. Its record lives under `.flai-cache`, which the file watcher skips. So a re-read on the story's move alone would usually still find no job.
- A rebase and resolve job already sends the channel notification `resolve` (`ResolveChanged`, `tellResolve` in `flai/internal/serve/autoresolve.go`) with step `rebase`, `close-out`, or `ended`, which the dashboard relays to the browser over the live-events socket (ADR-0182).

The decision to record, unless the work finds a reason against it:

1. flai serve sends the `resolve` notification with a new step, `state`, once `startState` has written a state job's record, naming the story.
2. The review page listens on the live-events socket for a `resolve` notification naming its story, and re-reads `resolve.status` when it follows no running job, then follows the job it finds as it follows one found on load.
3. A dashboard reading a step it does not know treats it as a change to re-read, so an older dashboard is unaffected; a newer dashboard with an older flai keeps today's behaviour, a reload.

Name I-0421 and S-0814 in its Context. This task waits for nothing.

## Done when

- An accepted ADR under `design/adrs/` records the three points above, or the decision the work found better with its reason, and `design/adrs/README.md` lists it.
- `flai check --strict` passes.

## Notes
