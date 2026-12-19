---
id: T-4298
type: task
nature: feature
title: "board.get gives the validating lane's line: the approved stories in order, what holds each, and the last send-back out of the lane with its cause and log"
status: done
parent: S-1013
owner: alex
created: 2026-12-18T00:38:48Z
updated: 2026-12-19T02:13:02Z
transitions:
  - to: ready
    at: 2026-12-19T01:39:18Z
    by: agent-S-1013
  - to: in-progress
    at: 2026-12-19T01:39:18Z
    by: agent-S-1013
  - to: done
    at: 2026-12-19T02:13:02Z
    by: agent-S-1013
stream: S-1013
tags: [cli, dashboard]
touches: [flai/internal/hostapi/lane.go, flai/internal/hostapi/lane_test.go, flai/internal/hostapi/hostapi.go]
usage:
  source: log
  seconds: 2024
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 828
      output: 42601
      cache_read: 7416731
      cache_write: 316034
      cost: 4.126
---
# T-4298 board.get gives the validating lane's line: the approved stories in order, what holds each, and the last send-back out of the lane with its cause and log

## Work

- `board.get` (`flai/internal/hostapi/hostapi.go`) already carries the merge queue as `queue`, through `mergequeue.OnBoard`. Add the lane in a new `flai/internal/hostapi/lane.go`, beside it, for a project whose workflow has a lane (`workflow.Lane`, S-1012). Give:
  - the lane's state, its limit, and the story in it;
  - the approved stories waiting in review, in the order the lane takes them, each with who approved it and when;
  - for each story in review that is not approved, or is approved but cannot enter, what holds it, in the words flai already uses;
  - for each story sent back out of the lane since it last entered review, the cause (`conflict`, `suite`, or `kluster`), the step, the thread, and the log path, from what S-1012 journals.
- Read the approvals and the order from where S-1008's ADR keeps them and S-1012 writes them. If the ADR runs the lane on the merge queue's code, give the queue's own view under the lane's name, and copy nothing.
- A project with no lane gets no `lane` key, so today's answer is unchanged.
- In `lane_test.go`, on S-1011's fixture with S-1012's `limit: true`, show: two approved stories in order, one held story with its reason, one story sent back with its cause and log, and no `lane` key on the baseline.

This task waits for no other task. It waits for the story's `after`: S-1012, which records the approvals and journals the send-backs.

## Done when

- `flai test flai/internal/hostapi` passes, `flaiover-flai` included.
- `lane_test.go` shows the line, the holds, and the send-back, and the baseline answer unchanged.

## Notes
