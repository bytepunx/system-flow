---
id: T-3744
type: task
nature: remediation
title: flai checks and the host API's checks methods read and write the run of the project they act for
status: done
parent: S-0884
owner: alex
created: 2026-12-08T03:15:45Z
updated: 2026-12-08T04:13:47Z
transitions:
  - to: ready
    at: 2026-12-08T03:56:59Z
    by: agent-S-0884
  - to: in-progress
    at: 2026-12-08T03:57:01Z
    by: agent-S-0884
  - to: done
    at: 2026-12-08T04:13:47Z
    by: agent-S-0884
stream: S-0884
tags: [flai]
touches: [flai/cmd/checks.go, flai/cmd/checks_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flai/internal/hostapi/logs.go, flai/internal/hostapi/logs_test.go, docs/users/flai-reference.md]
after: [T-3742]
usage:
  source: log
  seconds: 1006
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 49
      output: 13481
      cache_read: 3137412
      cache_write: 120599
      cost: 1.6442
---
# T-3744 flai checks and the host API's checks methods read and write the run of the project they act for

## Work

- In `flai/cmd/checks.go`, make `run`, `status`, `cancel`, and `tail` read and write the run of the project in the working directory, through the root-keyed calls T-3742 gives.
- In `flai/internal/hostapi/writes_host.go`, make `checks.status`, `checks.tail`, `checks.run`, and `checks.cancel` act on the run of the project the request names.
- In `flai/internal/hostapi/logs.go`, make `serveChecks` and `checksLogOwned` read a run's log from the project's `.flai-cache/checks/`, which `log.read` already reaches (ADR-0300).
- Add tests in `flai/cmd/checks_test.go` and `flai/internal/hostapi/writes_test.go` or `logs_test.go` with two projects that each have a story of the same ID: each command and method reads and cancels only its own project's run.

Waits for T-3742: it calls the root-keyed run, state, and cancel T-3742 writes.

## Done when

- `flai checks status|cancel|tail` and the host API's checks methods act on the run of the project they act for, and the two-project tests prove it.
- `flai test` passes on the changed paths, and flaiover's tests of the built flai pass (`flai test flaiover-flai`).

## Notes
