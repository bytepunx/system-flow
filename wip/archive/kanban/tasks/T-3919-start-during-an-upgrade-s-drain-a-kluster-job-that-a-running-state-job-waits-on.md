---
id: T-3919
type: task
nature: remediation
title: Start, during an upgrade's drain, a kluster job that a running state job waits on
status: done
parent: S-0923
owner: alex
created: 2026-12-09T18:10:52Z
updated: 2026-12-09T18:44:15Z
transitions:
  - to: ready
    at: 2026-12-09T18:33:48Z
    by: system-flow
  - to: in-progress
    at: 2026-12-09T18:33:48Z
    by: system-flow
  - to: done
    at: 2026-12-09T18:44:15Z
    by: agent-S-0923
stream: S-0923
tags: [serve, upgrade, kluster, flai]
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/upgrade.go]
after: [T-3918]
usage:
  source: log
  seconds: 627
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 642
      output: 26725
      cache_read: 4442704
      cache_write: 254457
      cost: 2.8779
---
# T-3919 Start, during an upgrade's drain, a kluster job that a running state job waits on

## Work

Criterion 1. Today `klusterPass.next` in `flai/internal/serve/kluster.go` calls `upgrade.beginKluster()`, which fails while `jobDrain` in `flai/internal/serve/upgrade.go` is draining. A queued deploy that a running state job waits on is never started, and the drain waits on that state job. The two wait on each other until the drain's 45-minute limit.

While the drain holds, let `next` start a queued kluster job that a running state or close-out job waits on, and count it in the drain. A job is waited on when its story and commit match the waits-on field T-3918 writes. The upgrade then waits for that kluster job too and runs once all have ended. Keep holding every other new kluster or close-out request as today (ADR-0320, ADR-0335). Log the start with the reason, such as "kluster deploy started during the upgrade's drain: S-nnnn's state job waits on it".

Write into the kluster job's state whether it is held for the upgrade, and for which version. `flai accept --dry-run` (T-3921) reads it to name what a waiting job waits on.

Waits for T-3918, whose waits-on field this task reads.

## Done when

- `upgrade_test.go` or `kluster_test.go` has the criterion's test: with an upgrade pending and a state job waiting on its deploy, the deploy runs, the state job ends, and the upgrade runs.
- A test shows that a kluster request no running job waits on is still held during the drain.
- `flai test` passes on the changed paths.

## Notes

Layer 2, beside T-3920 and T-3922, with no path in common.
