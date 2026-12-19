---
id: T-4308
type: task
nature: feature
title: flai check advises that the merge queue's keys do nothing while the workflow has the validating lane
status: done
parent: S-1013
owner: alex
created: 2026-12-19T01:38:56Z
updated: 2026-12-19T02:12:51Z
transitions:
  - to: ready
    at: 2026-12-19T01:39:18Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T01:39:19Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T02:12:51Z
    by: agent-S-1013
stream: S-1013
tags: []
touches: [flai/internal/check/check_workflow.go, flai/internal/check/workflow_test.go]
usage:
  source: log
  seconds: 2012
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 197
      output: 10156
      cache_read: 1768207
      cache_write: 75345
      cost: 0.9837
---
# T-4308 flai check advises that the merge queue's keys do nothing while the workflow has the validating lane

## Work

ADR-0394 choice 5 and its table of stories give S-1013 `flai check`'s advice on the merge queue's keys: while a project's workflow has the validating lane (read by role, `Workflow.Lane`), `merge_queue.batch_max` and `merge_queue.coalesce` in `system-flow.yaml` have no effect, and `flai check` advises so with a warning that `--strict` passes over, naming the keys set and the lane. A project without the lane gets nothing. The planner's tasks left this out. It waits for no task: no other task touches `flai/internal/check`.

## Done when

- A project whose workflow has the lane and whose manifest sets either key gets one advisory finding per key, naming the key and the lane's state; one without the lane, or setting neither key, gets none.
- `flai check --strict` passes with the advisory.
- Tests in `flai/internal/check/workflow_test.go` cover the three cases, and `flai test` on the changed paths passes.

## Notes
