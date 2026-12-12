---
id: T-4059
type: task
nature: remediation
title: Refuse a second checks run of a story while the first is live by its owner, not only by its check's PID
status: done
parent: S-0935
owner: alex
created: 2026-12-12T21:48:14Z
updated: 2026-12-12T21:56:35Z
transitions:
  - to: ready
    at: 2026-12-12T21:48:17Z
    by: agent-S-0935
  - to: in-progress
    at: 2026-12-12T21:48:17Z
    by: agent-S-0935
  - to: done
    at: 2026-12-12T21:56:35Z
    by: agent-S-0935
stream: S-0935
tags: []
touches: [flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, design/system/flai-cli.md]
usage:
  source: log
  seconds: 498
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 37
      output: 4550
      cache_read: 3270255
      cache_write: 77958
      cost: 1.3689
---
# T-4059 Refuse a second checks run of a story while the first is live by its owner, not only by its check's PID

## Work

`Checks.RunAs` in `flai/internal/serve/checks.go` refuses a second run of a story only when the state says running and the check's own process, `PID`, is alive. `PID` is 0 between checks, before the first, and while the run waits for its container's image, so a second run starts then and both write one state file (I-0458). Refuse on `existing.Live()` instead, which S-0921 added: it holds while the run's owning flai process, `Owner`, or its check's process is alive. Name the owner in the refusal when there is no check PID. Add a test in `checks_test.go` that writes a running state with a live `Owner` and `PID` 0 and expects the refusal, and one with a dead owner and `PID` 0 that runs. Waits for no task: it is the story's only one.

## Done when

- A checks run of a story is refused while the story's state says running and its owner is alive with `PID` 0.
- A state that says running with its owner and check dead does not refuse a new run.
- `flai test` passes on `flai/internal/serve`.

## Notes
