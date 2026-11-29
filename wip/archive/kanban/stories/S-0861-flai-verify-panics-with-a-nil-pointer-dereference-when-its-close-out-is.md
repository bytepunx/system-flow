---
id: S-0861
type: story
nature: remediation
title: flai verify panics with a nil pointer dereference when its close-out is interrupted under --record-issues
status: done
owner: alex
created: 2026-11-29T08:09:17Z
updated: 2026-11-29T08:58:06Z
transitions:
  - to: ready
    at: 2026-11-29T08:28:54Z
    by: orchestrator
  - to: in-progress
    at: 2026-11-29T08:29:03Z
    by: agent-S-0861
  - to: review
    at: 2026-11-29T08:56:54Z
    by: agent-S-0861
  - to: done
    at: 2026-11-29T08:58:06Z
    by: orchestrator
tags: [flai, verify]
topics: [verify, close-out]
touches: [flai/cmd/verify.go, flai/cmd/verify_test.go, design/issues/I-0430-flai-verify-panics-with-a-nil-pointer-dereference-when-its-close-out-is.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1682
  priced_by: harness
  turns:
    - day: 2026-11-29
      ceremony: 1
      work: 97
  models:
    - model: claude-opus-5-5
      input: 204
      output: 18734
      cache_read: 22907317
      cache_write: 246550
      cost: 6.9294
  strategic:
    - kind: planner
      seconds: 131
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 11432
          cache_read: 3192546
          cache_write: 142147
          cost: 2.0045
    - kind: orchestrator
      seconds: 112
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 44
          output: 428
          cache_read: 1574334
          cache_write: 216486
          cost: 0.5795
        - model: claude-sonnet-5-5
          input: 20
          output: 109
          cache_read: 192505
          cache_write: 62550
          cost: 0.2104
cost_of_delay:
  inputs:
    time_lost_per_cycle: 18m
    by: flai
    at: 2026-11-29T08:09:17Z
  value: 45
  by: planner-S-0861
  at: 2026-11-29T08:28:16Z
forecast:
  duration: 20m
  delivery: 2026-11-29T09:59:00Z
  basis: flai forecast's 12m (median 144 s per unit over 25 done small remediation stories, size 5), raised to 20m because the reproducing test must cancel a verify run mid-tier, which runVerify cannot do yet
  by: planner-S-0861
  at: 2026-11-29T08:28:16Z
finalized:
  by: orchestrator
  at: 2026-11-29T08:28:50Z
---
# S-0861 flai verify panics with a nil pointer dereference when its close-out is interrupted under --record-issues

## Goal

This story remediates [I-0430](../../../design/issues/I-0430-flai-verify-panics-with-a-nil-pointer-dereference-when-its-close-out-is.md), "flai verify panics with a nil pointer dereference when its close-out is interrupted under --record-issues". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0430 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0430 is closed with `flai issue close I-0430 --reason` saying what fixed it

## Tasks
- T-3674 Reproduce the panic: a test that interrupts a verify run under --record-issues
- T-3675 Keep the run's error apart from recordNotes' error in verifyStory
- T-3676 Close I-0430 with the reason naming the fix

## Notes

Cost of delay inputs set by flai from I-0430. time_lost_per_cycle 18m carried over from I-0430's Impact section. Its Impact time_lost_per_cycle was taken rather than the 9m derived from its cost and count.

### Planning

The cause, read in `flai/cmd/verify.go`, `(*app).verifyStory`: `stopped` is set from the run's `err` and `ctx.Err()`; under `--record-issues`, which the close-out passes, `recorded, err = a.recordNotes(...)` overwrites `err` with nil; `case stopped:` then calls `err.Error()` on nil and panics. The same overwrite drops a non-stopped run error, so the `case err != nil` branch loses it too. The fix the issue's instance recommends is taken: keep the run's error apart from `recordNotes`' error. `flai/cmd/verify_test.go` has no test of a stopped run.

Touches:

- `flai/cmd/verify.go`: design, the function the issue names; co-change confirms it.
- `flai/cmd/verify_test.go`: design, the issue names it as lacking a stopped-run test; co-change with `verify.go`.
- `design/issues/I-0430-flai-verify-panics-with-a-nil-pointer-dereference-when-its-close-out-is.md`: design, criterion 2 closes it.
- Left out of the co-change list (`flai touches suggest` from the two Go files): `flai/internal/verify/story.go`, `text.go`, the MCP and serve verify files, and the docs. The fix changes no behaviour a user reads, only removes the panic, so no reference or design text changes.

No folder touch. No `after`: the story reads nothing another open story writes.

Figures:

- Forecast: `flai forecast` gave 12m, the median 144 s per unit of size over 25 done small remediation stories on claude-opus-5-5, times size 5. Raised to 20m: the reproducing test must cancel a verify run while a tier runs, and `runVerify` in `verify_test.go` executes with no context of its own, so the test needs a little harness. Delivery moved by the same 8m.
- Cost of delay value: 45.00 USD a week, as `flai cod` works it out from the operator's input, 18m lost per 168h cycle at 150 USD an hour. It stands.

### Accepted by the orchestrator

- Verified: a20b942509edcfe4c866f38fe7bcc2b75fe1366e
- At: 2026-11-29T08:58:06Z

Verdict: pass
- 1: flai/cmd/verify.go, flai/cmd/verify_test.go
- 2: design/issues/I-0430-flai-verify-panics-with-a-nil-pointer-dereference-when-its-close-out-is.md, design/issues/summary.md
