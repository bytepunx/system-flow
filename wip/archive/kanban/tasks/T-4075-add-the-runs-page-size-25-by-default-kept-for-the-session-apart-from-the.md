---
id: T-4075
type: task
nature: remediation
title: Add the runs page size, 25 by default, kept for the session apart from the activity log's
status: done
parent: S-0966
owner: alex
created: 2026-12-14T20:34:01Z
updated: 2026-12-14T22:49:26Z
transitions:
  - to: ready
    at: 2026-12-14T22:47:01Z
    by: system-flow
  - to: in-progress
    at: 2026-12-14T22:47:01Z
    by: system-flow
  - to: done
    at: 2026-12-14T22:49:26Z
    by: agent-S-0966
stream: S-0966
tags: [dashboard]
touches: [flaiover/src/lib/strategic.ts, flaiover/src/lib/strategic.test.ts]
usage:
  source: log
  seconds: 145
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 16
      output: 4410
      cache_read: 978692
      cache_write: 39417
      cost: 0.5535
---
# T-4075 Add the runs page size, 25 by default, kept for the session apart from the activity log's

## Work

In `flaiover/src/lib/strategic.ts`, beside `ACTIVITY_PAGE_SIZE` and `keptPageSize`, add the page size a list of runs is shown at: `RUNS_PAGE_SIZE = 25`, `RUNS_PAGE_SIZES = [10, 25, 50, 100]`, a session key of its own, `RUNS_PAGE_SIZE_KEY = 'flaiover.runs-page-size'`, and `keptRunsPageSize` and `keepRunsPageSize`, which read and keep it as `keptPageSize` and `keepPageSize` do the activity log's. The activity log keeps its own 20 and its sizes, since 25 is not among them. Make the slicing that `pageRuns` does usable for any list, such as a generic `pageList(items, asked)` that `pageRuns` calls, so that the agent page can page its costed runs, which `pastRuns` already orders newest first. Test the new helpers in `flaiover/src/lib/strategic.test.ts`.

It waits for no task: the pager and both pages read what it adds.

## Done when

- `RUNS_PAGE_SIZE` is 25 and `RUNS_PAGE_SIZES` holds it.
- `keptRunsPageSize` answers 25 with nothing kept or a size the runs do not offer, and the kept size otherwise; `keepRunsPageSize` writes only under `RUNS_PAGE_SIZE_KEY`.
- A list is paged by page and size, the page held to the last one, and `pageRuns` answers as before.
- `flai test` passes on the changed paths.

## Notes
