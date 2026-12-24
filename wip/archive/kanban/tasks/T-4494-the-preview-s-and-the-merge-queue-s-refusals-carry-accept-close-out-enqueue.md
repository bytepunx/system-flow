---
id: T-4494
type: task
nature: improvement
title: The preview's and the merge queue's refusals carry Accept, Close out, Enqueue, Deploy, Tick, or Resume in the output accept and queue read
status: done
parent: S-1035
owner: alex
created: 2026-12-23T21:01:44Z
updated: 2026-12-24T17:52:15Z
transitions:
  - to: ready
    at: 2026-12-24T17:16:46Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T17:16:47Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T17:52:15Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/state.go, flai/internal/mergequeue/state_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/internal/hostapi/contract_test.go]
after: [T-4496]
usage:
  source: log
  seconds: 2128
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 606
      output: 45005
      cache_read: 9383973
      cache_write: 386193
      cost: 5.1092
---
# T-4494 The preview's and the merge queue's refusals carry Accept, Close out, Enqueue, Deploy, Tick, or Resume in the output accept and queue read

## Work

Carry the actions of rows B2, B88, B90, B91, and B95–B100, which TH-1582 group 2d added to this story:

- `AcceptWith` in `flai/internal/preview/accept.go` (B88): `accept.run` through the host. Setting git's identity stays in words.
- `QueueTiersBlocker` (B90): `verify.run` and `queue.add`; `--without-queue-tiers` stays in a shell (ADR-0221).
- `KlusterBlocker` (B91): `kluster.status` and `kluster.deploy`; `--without-kluster` stays in a shell (ADR-0385 § 4, as TH-1582 settled).
- `LaneHeldText` and `AddWith` in `flai/internal/mergequeue/state.go` (B2, B95): `item.move`, `accept.run`, and `queue.hold`.
- `Landable` and `Land` in `land.go` (B96): `accept.run`.
- `verified`, `unticked`, `klusterHolds`, and `NoBatchInLane` in `eligible.go` (B97–B100): `verify.run`, `item.criteria`, `kluster.deploy` or `item.move`, and `queue.add`.

They reach the dashboard through the output `flai accept` and `flai queue` print, as T-4404 decides it, and `mergequeue.Refusal`'s data, which `writes_methods.go` returns.

## Done when

- [ ] Each refusal carries its actions with the right method and parameters, and the tests named in the touches find them.

## Notes

Added by planner-E-0043 on 2026-12-23 for TH-1582 group 2d. S-1046 changes `preview/accept.go`, `land.go`, and `eligible.go` too; a trial merge judges them.
