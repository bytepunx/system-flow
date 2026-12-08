---
id: T-3753
type: task
nature: improvement
title: A story's checks panel shows, runs, and cancels its own project's run
status: done
parent: S-0887
owner: alex
created: 2026-12-08T03:16:45Z
updated: 2026-12-08T07:02:01Z
transitions:
  - to: ready
    at: 2026-12-08T06:53:56Z
    by: system-flow
  - to: in-progress
    at: 2026-12-08T06:53:57Z
    by: system-flow
  - to: done
    at: 2026-12-08T07:02:01Z
    by: agent-S-0887
stream: S-0887
tags: [flaiover]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, "flaiover/src/routes/api/items/[id]/checks/checks.test.ts", "flaiover/src/routes/api/items/[id]/checks/+server.ts"]
usage:
  source: log
  seconds: 484
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 46
      output: 13614
      cache_read: 3347799
      cache_write: 93969
      cost: 1.5539
---
# T-3753 A story's checks panel shows, runs, and cancels its own project's run

## Work

- In `flaiover/src/lib/components/Review.svelte`, make the checks tab (`loadChecks`, `watchChecks`, `runChecks`, and the cancel) show the project's checks and time limit that apply, and the status and log of the project's own run, as `checks.status` and `checks.tail` give them after S-0884.
- Tests: `Review.svelte.test.ts` for the panel; `flaiover/src/routes/api/items/[id]/checks/checks.test.ts` with two projects that each have a story of the same ID, each showing, running, and cancelling only its own run.

Waits for nothing in this story: it is the first layer. It shares no path with T-3752 and runs beside it.

## Done when

- The panel shows and acts on the project's own run, and the two-project test proves it.
- `flai test` passes on the changed paths, svelte-check included.

## Notes
