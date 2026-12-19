---
id: T-4292
type: task
nature: feature
title: "A test holds the lane's journal and S-1009's rework section together: every lane event counts where the section says it does"
status: done
parent: S-1012
owner: alex
created: 2026-12-18T00:20:28Z
updated: 2026-12-19T01:19:37Z
transitions:
  - to: ready
    at: 2026-12-19T00:43:10Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-19T00:43:11Z
    by: agent-S-1012
  - to: done
    at: 2026-12-19T01:19:37Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/lane_rework_test.go]
after: [T-4291]
usage:
  source: log
  seconds: 2186
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 183
      output: 31834
      cache_read: 5614274
      cache_write: 459691
      cost: 4.2048
---
# T-4292 A test holds the lane's journal and S-1009's rework section together: every lane event counts where the section says it does

## Work

- Add `flai/internal/serve/lane_rework_test.go`. Drive a story through the lane with the state lab and a fake accepter: it enters, its job starts, main moves by a path in its change set and the job restarts, it is sent back by a failing suite, it enters again, and it lands.
- Read the serve journal the run wrote with S-1009's rework section (`flai/internal/metrics/rework.go`) and check its `rework.weeks[]` and `items[].rework`: one send-back of cause `suite`, the revalidations the restart and the second entry make with who asked and their outcomes, `job_seconds` from the jobs' durations, and one story landed.
- When a lane event's form does not match what the section reads, change the journal entry in `lane.go` or `statejob.go` to the form `design/system/metrics.md`'s `## Rework (E-0041)` defines, not the section: S-1009 owns it. Widen this task's touches to the file changed.

This task waits for T-4291, the last of the tasks that write the lane's journal entries: entered (T-4288), landed and sent back (T-4290), and restarted (T-4291).

## Done when

- `flai test flai/internal/serve` passes with the new test.
- The test fails when a lane event is left out of the journal or written in another form.

## Notes
