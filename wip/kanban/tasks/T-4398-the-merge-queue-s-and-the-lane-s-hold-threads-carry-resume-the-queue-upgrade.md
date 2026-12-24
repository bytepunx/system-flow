---
id: T-4398
type: task
nature: improvement
title: The merge queue's and the lane's hold threads carry Resume the queue, Upgrade flai, or Publish
status: done
parent: S-1034
owner: alex
created: 2026-12-23T03:53:35Z
updated: 2026-12-24T17:38:05Z
transitions:
  - to: ready
    at: 2026-12-24T16:54:52Z
    by: agent-S-1034
  - to: in-progress
    at: 2026-12-24T16:54:53Z
    by: agent-S-1034
  - to: done
    at: 2026-12-24T17:38:04Z
    by: agent-S-1034
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/lane_test.go, flai/internal/mergequeue/preflight.go, flai/internal/mergequeue/preflight_test.go]
after: [T-4397]
usage:
  source: log
  seconds: 2591
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 311
      output: 16376
      cache_read: 4360937
      cache_write: 156036
      cost: 2.0985
---
# T-4398 The merge queue's and the lane's hold threads carry Resume the queue, Upgrade flai, or Publish

## Work

Criteria 1, 5, and 6. It waits for T-4397, whose constructors it uses.

- `queuePass.look` (`flai/internal/serve/mergequeue.go`, about line 350) and `holdWords.behind` (about lines 826–867, row A17): `queue.hold` to resume, `host.upgrade`, or `publish.run`, as each hold's words ask. Leave `flai check` and `flai thread resolve` (about line 773) to the ADR's place for them.
- `flai/internal/serve/lane.go` (title at about line 58, `flai queue hold`/`resume` at about line 127): the same. The inventory's section D says some of these write a log line, not a thread: carry actions only where an operator reads the text.
- `unfixedFindings` in `flai/internal/mergequeue/preflight.go` (row A19, placed in S-1034 on TH-1620): the hold thread's finding names no `flai test` for the operator, and carries `test.run` where it can run on the main checkout's uncommitted files; otherwise its words say what happened.
- A dirty main checkout's hold (`preview.DirtyMainMessage`) and `holdWords.text` (A18) keep their words: their button comes with S-1046.

## Done when

- Tests in `mergequeue_test.go`, `lane_test.go`, and `preflight_test.go` find the action for each hold reason, and the operator's words name no command.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Widened by agent-S-1034 to row A19.
