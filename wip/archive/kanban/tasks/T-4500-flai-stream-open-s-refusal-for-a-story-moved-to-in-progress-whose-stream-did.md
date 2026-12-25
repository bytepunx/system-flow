---
id: T-4500
type: task
nature: improvement
title: flai stream open's refusal for a story moved to in-progress whose stream did not open carries Open the narrative
status: done
parent: S-1043
owner: alex
created: 2026-12-23T21:08:01Z
updated: 2026-12-25T01:13:20Z
transitions:
  - to: ready
    at: 2026-12-25T00:48:35Z
    by: agent-S-1043
  - to: in-progress
    at: 2026-12-25T00:48:36Z
    by: agent-S-1043
  - to: done
    at: 2026-12-25T01:13:20Z
    by: agent-S-1043
stream: S-1043
tags: [cli]
touches: [flai/cmd/stream.go, flai/cmd/stream_open_test.go]
after: [T-4440]
usage:
  source: log
  seconds: 1484
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 42
      output: 10947
      cache_read: 2326803
      cache_write: 120421
      cost: 1.3326
  strategic:
    - kind: orchestrator
      seconds: 7
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 52
          cache_read: 175895
          cache_write: 15726
          cost: 0.0724
---
# T-4500 flai stream open's refusal for a story moved to in-progress whose stream did not open carries Open the narrative

## Work

Inventory row B19 in `design/system/flaiover-dashboard.md`, which TH-1582 group 3 gives this story for its `flai stream open` step.

- `newStreamOpenCmd` in `flai/cmd/stream.go` (about line 100) refuses a story it moved to in-progress whose stream did not open, with "finish it with `flai stream open`". `flai story start`, and so the host API's `story.start`, returns that refusal.
- Carry **Open the narrative** for the story on that refusal's JSON, through the constructor T-4440 adds in `flai/internal/actions/action.go`, as S-1035 decided for a flai command's refusal. S-1035 adds the `story.start` action to the same refusal first: keep it.
- The words for a shell user and for a story's agent keep the command.

## Done when

- [ ] A test in `flai/cmd/stream_open_test.go` finds the action on the refusal for a moved story whose stream did not open.
- [ ] `flai test` on the changed paths passes.

## Notes

Added by planner-S-1043 on 2026-12-23. The earlier plan counted B19 as covered, but no task changed its refusal: T-4442 changes only `flai stream open`'s help in the same file.
