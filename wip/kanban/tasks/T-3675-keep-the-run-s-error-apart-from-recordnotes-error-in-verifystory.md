---
id: T-3675
type: task
nature: remediation
title: Keep the run's error apart from recordNotes' error in verifyStory
status: done
parent: S-0861
owner: alex
created: 2026-11-29T08:28:34Z
updated: 2026-11-29T08:38:06Z
transitions:
  - to: ready
    at: 2026-11-29T08:34:40Z
    by: agent-S-0861
  - to: in-progress
    at: 2026-11-29T08:34:40Z
    by: agent-S-0861
  - to: done
    at: 2026-11-29T08:38:06Z
    by: agent-S-0861
stream: S-0861
tags: [flai, verify]
touches: [flai/cmd/verify.go]
after: [T-3674]
usage:
  source: log
  seconds: 206
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 4
      output: 68
      cache_read: 458055
      cache_write: 1751
      cost: 0.1787
---
# T-3675 Keep the run's error apart from recordNotes' error in verifyStory

## Work

In `flai/cmd/verify.go`, `(*app).verifyStory`, give `recordNotes` an error variable of its own, so that recording the notes under `--record-issues` no longer sets the run's `err` to nil. The `case stopped:` branch then reports the error that stopped the run, and the `case err != nil:` branch keeps a run error it loses today. A failure of `recordNotes` itself still returns `exitVerifyUnusable` with its message, as now. Change nothing else the command prints or exits with.

It waits for T-3674, whose test reproduces the panic: the fix is done when that test passes.

## Done when

- T-3674's test passes, and so does every other test in `flai/cmd/verify_test.go`.
- `flai test flai/cmd/verify.go flai/cmd/verify_test.go` passes.

## Notes
