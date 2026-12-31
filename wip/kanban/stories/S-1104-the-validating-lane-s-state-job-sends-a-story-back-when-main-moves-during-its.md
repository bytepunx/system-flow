---
id: S-1104
type: story
nature: remediation
title: The validating lane's state job sends a story back when main moves during its suites on paths the story does not change
status: in-progress
owner: alex
created: 2026-12-30T15:04:44Z
updated: 2026-12-31T08:03:57Z
transitions:
  - to: ready
    at: 2026-12-31T04:40:55Z
    by: alex
  - to: in-progress
    at: 2026-12-31T08:00:19Z
    by: agent-S-1104
blocked:
  - from: 2026-12-31T08:00:23Z
    reason: awaiting the operator on TH-1784
tags: [cli]
topics: [workflow, acceptance]
touches: [design/adrs/README.md, flai/internal/verify/story.go, flai/internal/verify/over_test.go, flai/cmd/verify.go, flai/cmd/verify_test.go, docs/users/flai-reference.md, docs/operators/settings.md, flai/internal/serve/statejob.go, flai/internal/serve/lane_restart.go, flai/internal/serve/lane_restart_test.go, design/system/workflow.md, design/system/flai-cli.md, design/system/workflow-agents.md, docs/users/flai.md, design/issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md, design/issues/summary.md, flai/internal/serve/lane_rework_test.go, design/adrs/0426-a-validating-lane-s-state-job-has-flai-verify-judge-the-branch-over-the-commit.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 223
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 23011
          cache_read: 3773197
          cache_write: 329775
          cost: 3.8532
    - kind: orchestrator
      seconds: 125
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 74
          cache_read: 722720
          cache_write: 147254
          cost: 1.1063
cost_of_delay:
  inputs:
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:04:44Z
  value: 62.5
  by: planner-S-1104
  at: 2026-12-30T15:14:03Z
forecast:
  duration: 1h27m
  delivery: 2026-12-31T10:54:00Z
  basis: "Its own forecast of 1h27m; 1st in the pull order with an in-progress limit of 1, behind S-1107."
  by: flai
  at: 2026-12-31T07:31:22Z
finalized:
  by: alex
  at: 2026-12-31T04:40:51Z
---
# S-1104 The validating lane's state job sends a story back when main moves during its suites on paths the story does not change

## Goal

This story remediates [I-0559](../../../design/issues/I-0559-the-validating-lane-s-state-job-sends-a-story-back-when-main-moves-during-its.md), "The validating lane's state job sends a story back when main moves during its suites on paths the story does not change". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0559 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0559 is closed with `flai issue close I-0559 --reason` saying what fixed it

## Tasks
- T-4762 flai verify --over judges a story's branch against the commit of main it was rebased over, by an ADR
- T-4763 The lane's state job runs each suite over the commit of main its rebase ran over, with a test that reproduces I-0559
- T-4764 The design and the user guide say what the lane's suites are judged over, and what flai verify --over does
- T-4765 I-0559 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0559. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-28T19:16:30Z, 1.8 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1104 on 2026-12-30. The plan's thread on this story asks for the solution to be confirmed.

The cause, read in the code and in TH-1656. The lane's job runs `flai verify` once per suite. It judges main's move itself at each step's end (`mainMoved` in `flai/internal/serve/lane_restart.go`), and rightly went on. The next suite's `flai verify` then judged main again, in its sync step, by an older and stricter rule: any commit outside flai's folders stops it. The job took that stop for a failed suite.

The proposed solution: the job tells each suite's `flai verify` which commit of main its rebase ran over, with a new flag `--over`, and the sync step judges the branch over that commit. The job alone judges main's moves, as ADR-0397 §4 says.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/serve/statejob.go`, `lane_restart.go`, `lane_restart_test.go` | Goal: the suite step's command, the commit it needs, and the lab that moves main during a job. |
| `flai/internal/serve/lane_rework_test.go` | Layout: it matches the suite's exact command in the same lab. |
| `flai/internal/verify/story.go`, `flai/cmd/verify.go` | Goal: the sync step that stopped the suite, and its flags. |
| `flai/cmd/verify_test.go` | Co-change, 32%. |
| `flai/internal/verify/over_test.go` | Layout: a new test file, since `story_test.go` is over 2,000 lines. |
| `docs/users/flai-reference.md`, `docs/operators/settings.md` | Co-change, 25%, and layout: `make flai-reference` writes a new flag into both. |
| `design/adrs/README.md` | Design: the index row of the ADR that refines ADR-0394 and ADR-0397. The ADR's own file has no number yet. |
| `design/system/workflow.md`, `flai-cli.md`, `workflow-agents.md`, `docs/users/flai.md` | Design, and co-change for all but `workflow-agents.md`: each gives the suite's command or `flai verify`'s flags. |
| I-0559's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `flai/internal/verify/story_test.go`, co-change 35%: the new tests go in `over_test.go`.
- `flai/internal/serve/statejob_test.go`, co-change 15%: its labs record no commit of main, so their commands stay as they are.
- `flai/internal/closeout/closeout.go`, 12%: `Job.Base` already keeps the commit.
- `flai/internal/serve/verifyjob.go` and the `close-out.sh` scripts, 12% and 9%: a close-out keeps its rule, that a story moving to review contains main.
- `flai/internal/preview/accept.go`, 8%: the landing's judgement does not change.

Forecast 1h27m: flai's figure, unchanged. S-1073, a remediation in the same package with 17 touches, took 1h28m of agent time. S-1097, a smaller change to the same suite step, took 40m and adds no flag.

Cost of delay 62.50 USD a week: flai's figure, unchanged. One occurrence of 25m is recorded since the lane began.

No `after`: the story reads no other open story's output. S-1097 and S-1101 change `statejob.go` too, which a trial merge judges.
