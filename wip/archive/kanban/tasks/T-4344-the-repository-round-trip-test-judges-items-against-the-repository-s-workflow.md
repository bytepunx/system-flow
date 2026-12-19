---
id: T-4344
type: task
nature: remediation
title: The repository round-trip test judges items against the repository's workflow, not the baseline
status: done
parent: S-1016
owner: alex
created: 2026-12-19T22:40:28Z
updated: 2026-12-19T22:50:17Z
transitions:
  - to: ready
    at: 2026-12-19T22:40:34Z
    by: system-flow
  - to: in-progress
    at: 2026-12-19T22:40:34Z
    by: system-flow
  - to: done
    at: 2026-12-19T22:50:17Z
    by: agent-S-1016
stream: S-1016
tags: []
touches: [flai/internal/workitem/workitem_test.go]
after: [T-4317]
usage:
  source: log
  seconds: 583
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 12945
      cache_read: 1382667
      cache_write: 59488
      cost: 0.8935
---
# T-4344 The repository round-trip test judges items against the repository's workflow, not the baseline

## Work

`roundTripProblems` in `flai/internal/workitem/workitem_test.go` validates each item with `Item.Validate`, which judges states against the baseline workflow. This repository's board has the validating state since S-1013, and S-1015's archived file holds a transition to it, so `TestRoundTripRepositoryItems` fails every close-out's integration tier (I-0504). Give `roundTripProblems` the workflow to judge by and validate with `ValidateIn`, passing each caller's `r.Flow()`. It waits for T-4317 only because it was found at the close-out after the last task; it touches no path another task does. `TestRoundTripRepositoryItems` itself is the reproduction: it fails on this repository without the change.

## Done when

`TestRoundTripRepositoryItems` passes on this repository, and the other round-trip tests still pass.

## Notes
