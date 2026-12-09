---
id: T-3918
type: task
nature: remediation
title: Record in a job's record what it waits on, and since when
status: done
parent: S-0923
owner: alex
created: 2026-12-09T18:10:43Z
updated: 2026-12-09T18:33:30Z
transitions:
  - to: ready
    at: 2026-12-09T18:22:01Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T18:22:02Z
    by: system-flow
  - to: done
    at: 2026-12-09T18:33:30Z
    by: agent-S-0923
stream: S-0923
tags: [serve, close-out, flai]
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go]
usage:
  source: log
  seconds: 688
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 351
      output: 14624
      cache_read: 2431093
      cache_write: 139241
      cost: 1.5748
---
# T-3918 Record in a job's record what it waits on, and since when

## Work

Give a job's record, `closeout.Job` and its `StateSteps` in `flai/internal/closeout/closeout.go`, a field that names what the job waits on. It holds the kind (a kluster deploy or checks run), the story, the commit, and the time the wait began. `ReadStateJob` and the close-out job's reader return it.

In `awaitKluster` in `flai/internal/serve/statejob.go`, write the field when the step starts to wait for the kluster pass. Clear it when the record answers or the step ends. Today the wait is only a log line in `S-nnnn.state.log`.

The other tasks read this field. The drain (criterion 1), the long-wait report (criterion 3), and `flai accept --dry-run` (criterion 4) all wait for this task.

## Done when

- A state job that waits for its deploy has a record whose waits-on field names the kluster deploy, the story, the commit, and the time the wait began. The field is empty once the step ends.
- `closeout_test.go` covers reading and writing the field. `statejob_test.go` covers a state job that writes and then clears it.
- `flai test` passes on the changed paths.

## Notes

Layer 1. Waits for no task.
