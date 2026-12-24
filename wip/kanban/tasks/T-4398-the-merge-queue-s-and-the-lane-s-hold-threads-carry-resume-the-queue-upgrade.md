---
id: T-4398
type: task
nature: improvement
title: The merge queue's and the lane's hold threads carry Resume the queue, Upgrade flai, or Publish
status: backlog
parent: S-1034
owner: alex
created: 2026-12-23T03:53:35Z
updated: 2026-12-23T03:53:35Z
transitions: []
stream: S-1034
tags: [cli]
touches: [flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/internal/serve/lane.go, flai/internal/serve/lane_test.go]
after: [T-4397]
---
# T-4398 The merge queue's and the lane's hold threads carry Resume the queue, Upgrade flai, or Publish

## Work

Criteria 1 and 5. It waits for T-4397, whose constructors it uses.

- `queuePass.look` (`flai/internal/serve/mergequeue.go`, about line 350) and `holdWords.behind` (about lines 826–867): `queue.hold` to resume, `host.upgrade`, or `publish.run`, as each hold's words ask. Leave `flai check` and `flai thread resolve` (about line 773) to the ADR's place for them.
- `flai/internal/serve/lane.go` (title at about line 58, `flai queue hold`/`resume` at about line 127): the same.
- A dirty main checkout's hold (`preview.DirtyMainMessage`) keeps its words: its button comes with its own story.

## Done when

- Tests in `mergequeue_test.go` and `lane_test.go` find the action for each hold reason.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
