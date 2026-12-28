---
id: T-4446
type: task
nature: improvement
title: A host API method starts the design system as flai design init does, refused when one exists
status: done
parent: S-1045
owner: alex
created: 2026-12-23T04:01:51Z
updated: 2026-12-25T01:54:02Z
transitions:
  - to: ready
    at: 2026-12-25T01:20:50Z
    by: agent-S-1045
  - to: in-progress
    at: 2026-12-25T01:20:51Z
    by: agent-S-1045
  - to: done
    at: 2026-12-25T01:54:01Z
    by: agent-S-1045
stream: S-1045
tags: [cli]
touches: [flai/internal/hostapi/design.go, flai/internal/hostapi/design_test.go, flai/internal/hostapi/writes_test.go, flaiover/src/lib/server/agent.ts, flai/internal/hostapi/action_spec.go, flai/internal/hostapi/guardreads_test.go]
after: [T-4481]
usage:
  source: log
  seconds: 1990
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 462
      output: 25707
      cache_read: 8836220
      cache_write: 291731
      cost: 4.2618
  strategic:
    - kind: orchestrator
      seconds: 5
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 6
          cache_read: 19239
          cache_write: 783
          cost: 0.0075
---
# T-4446 A host API method starts the design system as flai design init does, refused when one exists

## Work

Criterion 1. It waits for nothing in this story; the story waits for S-1031 and S-1032.

- Add the write spec in `flai/internal/hostapi/design.go`, beside its reads, and merge it where its specs are merged. Its `build` runs `flai design init` (`flai/cmd/design.go`, about line 59). Refuse it when the design system's files exist.
- Add it to the contract test.

## Done when

- Tests in `design_test.go` cover a run, a project that has a design system, and the host action off.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
