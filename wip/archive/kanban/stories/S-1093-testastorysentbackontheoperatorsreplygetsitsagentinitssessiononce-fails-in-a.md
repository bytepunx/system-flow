---
id: S-1093
type: story
nature: remediation
title: "TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back"
status: done
owner: alex
created: 2026-12-30T12:32:57Z
updated: 2026-12-30T13:00:00Z
transitions:
  - to: ready
    at: 2026-12-30T12:51:06Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-30T12:51:16Z
    by: agent-S-1093
  - to: review
    at: 2026-12-30T12:56:29Z
    by: agent-S-1093
  - to: validate
    at: 2026-12-30T12:58:57Z
    by: flai
  - to: done
    at: 2026-12-30T13:00:00Z
    by: orchestrator
tags: [flai]
topics: [testing]
touches: [design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 320
  priced_by: harness
  turns:
    - day: 2026-12-30
      ceremony: 1
      test_runs: 1
      work: 14
  subagents:
    - type: verifier
      runs: 1
      calls: 5
      cost: 0.2937
      last: 2026-12-30T12:55:28Z
  models:
    - model: claude-opus-5-6
      input: 36
      output: 10291
      cache_read: 3414157
      cache_write: 261490
      cost: 2.9807
    - model: claude-sonnet-5-6
      input: 12
      output: 6390
      cache_read: 260361
      cache_write: 81478
      cost: 0.2937
  strategic:
    - kind: planner
      seconds: 154
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 14630
          cache_read: 2892350
          cache_write: 222963
          cost: 2.6549
    - kind: orchestrator
      seconds: 211
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 41
          output: 359
          cache_read: 1782426
          cache_write: 295689
          cost: 2.6263
        - model: claude-sonnet-5-6
          input: 18
          output: 116
          cache_read: 494182
          cache_write: 88672
          cost: 0.3075
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h56m
    by: flai
    at: 2026-12-30T12:32:57Z
  value: 2.5
  by: planner-S-1093
  at: 2026-12-30T12:49:04Z
forecast:
  duration: 15m
  delivery: 2026-12-31T00:06:00Z
  basis: "flai's 12m (168 s per unit of size, 2 criteria and 2 touches) plus 3m for the repeated test runs; the fix is on main, so no code change is expected. 16th in the pull order with an in-progress limit of 4."
  by: planner-S-1093
  at: 2026-12-30T12:49:04Z
finalized:
  by: orchestrator
  at: 2026-12-30T12:50:31Z
evidence:
  - criterion: The cause I-0577 describes no longer occurs, with a test that reproduces it where one fits
    commit: aa0c665260eedb3a34a9947cade4d62d9b7fda2f
    files: [design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md]
    test: "The two tests I-0577 names, 15 repeats each: 27 of 30 fail without the wait of d66f48bfc (already on main), 30 of 30 pass with it, 30 of 30 with GOMAXPROCS=1"
    by: agent-S-1093
    at: 2026-12-30T12:56:26Z
  - criterion: "I-0577 is closed with `flai issue close I-0577 --reason` saying what fixed it"
    commit: aa0c665260eedb3a34a9947cade4d62d9b7fda2f
    files: [design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md, design/issues/summary.md]
    test: "flai issue close I-0577 --reason naming d66f48bfc; the close-out's flai check and markdown lint passed"
    by: agent-S-1093
    at: 2026-12-30T12:56:26Z
---
# S-1093 TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back

## Goal

This story remediates [I-0577](../../../design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md), "TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0577 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0577 is closed with `flai issue close I-0577 --reason` saying what fixed it

## Tasks
- T-4713 Confirm that d66f48bfc stops a second look starting the agent again for the same send back, and close I-0577

## Notes

Cost of delay inputs set by flai from I-0577. time_lost_per_cycle 1h56m: 29m per occurrence × 4 occurrences ÷ 1 cycle of 168h (first reported 2026-12-29T17:47:40Z, 0.8 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1093 on 2026-12-30, against main at `332553f00`.

The fix is already on main: `d66f48bfc`, committed for S-1075 at 2026-12-29T20:19:34Z and accepted with it.

The cause was in the tests, not in flai. Their helper `replyOnFinding`, in `flai/internal/serve/agents_restart_test.go`, dated the operator's reply one second ahead. A stub run that ended within that second was older than the reply, so `startOnReplies` rightly started the agent again. The helper now returns only once the reply's time has come. I-0576 records the same cause and is closed.

What supports this:

- I-0577's second instance guesses at another cause, a run that starts in the same second as the send back. The code does not bear it out: `replySentBacks` skips such a run, and `replyRead` counts the reply as read by a run that starts in the reply's second or later.
- I-0577's fourth instance, S-1070's, is dated after the fix, but its branch did not have the fix yet.
- S-1081 changed `flai/internal/serve` after the fix. Its three recorded runs of the `integration-changed` tier on 2026-12-30 passed.
- `replyOnFinding` is the only caller in the package that dates an operator's reply ahead of now.

The proposed solution is to confirm the fix by repeated runs, with the two tests themselves as the reproduction, and to close I-0577 citing `d66f48bfc`. The planner could not run the tests: no Go toolchain is on its `PATH`.

Touches:

- `design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md` and `design/issues/summary.md`: layout. `flai issue close` writes these two files.
- `flai/internal/serve/agents_restart_test.go` is left out, because no change to it is expected. `flai touches suggest` on it listed `agents_restart.go` at 87% and `harness.go` at 47%, left out for the same reason.

The story declared no touches, and no folder touch is kept.

Figures:

- Forecast 15m, up from flai's 12m, for the repeated test runs. The branch should change only issue files, so its close-out runs no Go tests.
- Cost of delay 2.5 USD a week, down from the 290 USD that flai's inputs give: 1h56m lost per 168h cycle at 150 USD an hour. That loss stopped when the fix reached main. What is left is an open issue that `design/issues/summary.md` still lists: about 1m a cycle, or 2.5 USD a week, as S-0936 was valued for the same reason. The inputs are left as flai set them.

The story names no `after`. It reads nothing that an open story writes.
- 2026-12-30T12:58:57Z: moved to validate: approved by orchestrator at 2026-12-30T12:58:00Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: aa0c665260eedb3a34a9947cade4d62d9b7fda2f
- Lane: S-1093-20261230T125858Z
- Enqueued verified: aa0c665260eedb3a34a9947cade4d62d9b7fda2f
- At: 2026-12-30T13:00:00Z

Verdict: pass, both criteria met, verified at aa0c665260eedb3a34a9947cade4d62d9b7fda2f; the fix, d66f48bfc, is already on main and in place, and the saved repeated runs fail 27 of 30 without it and pass 30 of 30 with it

- 1: design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md
- 2: design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md, design/issues/summary.md
