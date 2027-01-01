---
id: S-1130
type: story
nature: remediation
title: A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it
status: done
owner: alex
created: 2026-12-31T23:45:43Z
updated: 2027-01-01T00:50:27Z
transitions:
  - to: ready
    at: 2026-12-31T23:51:23Z
    by: alex
  - to: in-progress
    at: 2026-12-31T23:51:48Z
    by: agent-S-1130
  - to: review
    at: 2027-01-01T00:34:57Z
    by: agent-S-1130
  - to: validate
    at: 2027-01-01T00:42:39Z
    by: flai
  - to: done
    at: 2027-01-01T00:50:27Z
    by: orchestrator
blocked:
  - from: 2026-12-31T23:51:48Z
    until: 2026-12-31T23:52:24Z
    reason: awaiting the operator on TH-1824
tags: [flai]
touches: [flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/kluster.go, flai/internal/serve/forge.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_restart.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, design/adrs/README.md, design/system/flai-cli.md, docs/operators/index.md, design/issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md, design/issues/summary.md, flai/internal/serve/lane_restart_test.go, flai/internal/serve/quoted_output_test.go, flai/internal/serve/statejob_flai_test.go, design/adrs/0432-a-send-back-whose-thread-cannot-be-written-starts-the-story-s-agent-from-the.md, flai/internal/serve/agents_launch.go, flai/internal/serve/sendback_record.go, flai/internal/serve/sendback_record_test.go, flai/internal/serve/claudecheck.go, flai/internal/serve/curate.go, flai/internal/serve/tier_schedule.go, flai/internal/serve/tier_schedule_test.go]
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
  seconds: 2596
  priced_by: harness
  turns:
    - day: 2026-12-31
      test_runs: 2
      work: 15
    - day: 2027-01-01
      test_runs: 1
      work: 58
  subagents:
    - type: verifier
      runs: 3
      calls: 41
      cost: 1.7451
      last: 2027-01-01T00:31:03Z
  models:
    - model: claude-opus-5-6
      input: 3870
      output: 97070
      cache_read: 13492248
      cache_write: 829700
      cost: 11.2929
    - model: claude-sonnet-5-6
      input: 90
      output: 39652
      cache_read: 4117822
      cache_write: 374664
      cost: 1.7451
  strategic:
    - kind: planner
      seconds: 235
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 38
          output: 26737
          cache_read: 4320188
          cache_write: 294063
          cost: 3.7514
    - kind: orchestrator
      seconds: 235
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 47
          output: 270
          cache_read: 2643264
          cache_write: 247165
          cost: 3.7059
        - model: claude-sonnet-5-6
          input: 6
          output: 30
          cache_read: 57418
          cache_write: 43313
          cost: 0.053
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5h
    by: flai
    at: 2026-12-31T23:45:43Z
  value: 750
  by: planner-S-1130
  at: 2026-12-31T23:50:14Z
forecast:
  duration: 1h31m
  delivery: 2027-01-01T02:03:00Z
  basis: "Its own forecast of 1h31m; 1st in the pull order with an in-progress limit of 2, behind S-1117."
  by: flai
  at: 2026-12-31T23:51:40Z
finalized:
  by: alex
  at: 2026-12-31T23:51:18Z
evidence:
  - criterion: The cause I-0614 describes no longer occurs, with a test that reproduces it where one fits
    commit: 8f4bf91dd45dd3ea9e35ab2c504d3de0126c606f
    files: [flai/internal/sendback/sendback.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/sendback_record.go, flai/internal/harness/harness.go, flai/internal/serve/quoted_output_test.go, flai/internal/serve/sendback_record_test.go]
    test: "TestARebaseAndResolveOpensItsThreadWhateverTheFindingsSay reproduces I-0614 and fails without the fix; TestAStorySentBackWithNoThreadGetsItsAgentFromTheRecord holds the start with no thread"
    by: agent-S-1130
    at: 2027-01-01T00:34:40Z
  - criterion: "I-0614 is closed with `flai issue close I-0614 --reason` saying what fixed it"
    commit: 8f4bf91dd45dd3ea9e35ab2c504d3de0126c606f
    files: [design/issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md, design/issues/summary.md]
    test: I-0614 is status closed with its reason, and design/issues/summary.md no longer lists it
    by: agent-S-1130
    at: 2027-01-01T00:34:40Z
---
# S-1130 A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it

## Goal

This story remediates [I-0614](../../../design/issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md), "A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0614 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0614 is closed with `flai issue close I-0614 --reason` saying what fixed it

## Tasks
- T-4860 sendback.Thread quotes its words whole when the project's markdown lint refuses them, so a send back still gets its thread
- T-4861 The threads flai serve writes with a tool's output quote it through mdlint.Fenced
- T-4862 A story a job sent back with no thread gets its agent from the job's record, and the operator is told
- T-4863 The design and the operators guide say how a send back is quoted and what happens with no thread, and I-0614 is closed

## Notes

Cost of delay inputs set by flai from I-0614. time_lost_per_cycle 5h: 5h per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T15:20:06Z, 1.4 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1130 on 2026-12-31. The plan's thread on this story asks the operator to confirm the solution.

The cause, read in the code. `stepText` in `flai/internal/serve/resolvejob.go` writes each finding as a list item. A blank line in a finding's message gets four spaces from `verify.Finding.Text` and two from the list item. That is the line of six spaces MD009 refused. The state job, the kluster pass, the forge push, and the continued rebase also quote output without `mdlint.Fenced`, which S-0614 wrote for the merge queue. `sendback.Thread` has no fallback when the lint refuses, and `startAcceptSentBack` starts an agent only on an open thread.

The proposed solution has three parts:

- The writers quote output through `mdlint.Fenced`.
- `sendback.Thread` writes the whole text in one block when the lint still refuses it.
- A send back with no thread starts the agent from the job's record and tells the operator.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `resolvejob.go`, `statejob.go`, and `sendback.go` | Goal: the two jobs' send backs and the function that writes their thread. |
| `kluster.go`, `forge.go`, and `closeoutcontinue.go` | Layout: the other writers in `flai/internal/serve` that quote output without `mdlint.Fenced`. |
| `agents_restart.go`, `agents_start.go`, and `agents.go` | Layout and co-change: they start an agent for a send back and record its thread. |
| `flai/internal/harness/harness.go` | Co-change, 18%: its prompt for a send back always names a thread. |
| `operator_text_test.go` | References: it lists the functions whose words the operator reads. |
| The test beside each changed Go file | Co-change and layout. |
| `design/system/flai-cli.md`, `docs/operators/index.md` | Design: they say what a send back does. |
| `design/adrs/README.md` | Design: the index row of the ADR T-4862 writes. |
| I-0614's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `flai/cmd/accept.go`, co-change 13%: it calls `sendback.Thread` and gets the fallback unchanged. Its text quotes paths, not a tool's output.
- `flai/internal/mdlint/quote.go`: `Fenced` already handles trailing spaces, tabs, and control characters.
- `flai/internal/mergequeue/bisect.go` and `flai/internal/serve/forgestatus.go`: both use `Fenced` and have a fallback.
- `design/system/flaiover-dashboard.md`, which names `stepText`, `failureText`, and `klusterFailureText`: none is renamed.

Forecast 1h31m, flai's figure, unchanged. S-0614, which did the same for the merge queue alone, took 38m of agent time. Delivery is flai's too, from a place near the end of the pull order.

Cost of delay 750 USD a week, flai's figure, unchanged. It counts the one occurrence I-0614 records, at 5h of a story sitting idle. The issue also names seven more refused threads since 2026-12-07, whose cost nobody measured.

No `after`: the story reads no other open story's output. S-1121 and S-1122 also change files it touches, which a trial merge judges.
- 2027-01-01T00:42:39Z: moved to validate: approved by orchestrator at 2027-01-01T00:41:32Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 01fe0825eb5177be521b5919c9f658beb8a3d5d8
- Lane: S-1130-20270101T004241Z
- Enqueued verified: 800a792b4b336ca933d26350052db2e26603e54b
- At: 2027-01-01T00:50:27Z

Verdict: both criteria are met at 800a792b4b336ca933d26350052db2e26603e54b, where the close-out passed. One test gap holds neither: no test has a run still live when flai serve looks for a send back with no thread.

- 1: flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/sendback_record.go, flai/internal/serve/quoted_output_test.go, flai/internal/serve/sendback_record_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go
- 2: design/issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md, design/issues/summary.md
