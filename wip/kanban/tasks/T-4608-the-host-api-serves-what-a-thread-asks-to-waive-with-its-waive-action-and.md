---
id: T-4608
type: task
nature: improvement
title: The host API serves what a thread asks to waive with its Waive action, and passes a refused resolve's action to the dashboard
status: done
parent: S-1075
owner: alex
created: 2026-12-28T23:58:02Z
updated: 2026-12-29T13:29:09Z
transitions:
  - to: ready
    at: 2026-12-29T13:29:08Z
    by: agent-S-1075
  - to: in-progress
    at: 2026-12-29T13:29:08Z
    by: agent-S-1075
  - to: done
    at: 2026-12-29T13:29:09Z
    by: agent-S-1075
stream: S-1075
tags: [cli, dashboard]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/hostapi/writes_streams.go, flai/internal/hostapi/writes_test.go, flai/cmd/hostapi.go, docs/users/flai-reference.md]
after: [T-4606]
usage:
  source: log
  seconds: 1
  estimated: true
  priced_by: harness
  models: []
---
# T-4608 The host API serves what a thread asks to waive with its Waive action, and passes a refused resolve's action to the dashboard

## Work

- `threads.list` in `flai/internal/hostapi/hostapi.go` serves the state `threads.View` gives a thread that asks a waiver. While a named criterion is unsettled and the thread is not resolved, it serves the action **Waive criteria n, m** beside it, for the unsettled ones alone, through `serveActions`. So the dashboard shows the step before the operator tries to resolve.
- `thread.resolve` in `writes_streams.go` maps exit 4 to `Refused`, as `item.criteria` does, so the refusal's action reaches the dashboard in `data.actions`.
- The help of `flai hostapi` in `flai/cmd/hostapi.go` says that `threads.list` serves the ask. Write `docs/users/flai-reference.md` again with `make flai-reference`.

It waits for T-4606: the refusal it maps is what `flai thread resolve --json` prints, and both change the reference.

## Done when

- `hostapi_test.go` covers a thread that asks a waiver: both criteria unsettled, one waived, both waived, and the thread resolved. The action is there in the first two alone, and names only what is unsettled.
- A test runs the served action's params through `item.criteria`, and a story changed since the read gives a conflict.
- `writes_test.go` covers `thread.resolve` refused with its action, and passed with a reason.
- A thread that asks no waiver is served as before.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1075.
