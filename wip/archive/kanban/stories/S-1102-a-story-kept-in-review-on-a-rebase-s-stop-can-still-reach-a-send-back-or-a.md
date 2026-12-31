---
id: S-1102
type: story
nature: remediation
title: A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open
status: done
owner: alex
created: 2026-12-30T12:33:08Z
updated: 2026-12-31T13:47:41Z
transitions:
  - to: ready
    at: 2026-12-30T14:56:19Z
    by: alex
  - to: in-progress
    at: 2026-12-31T11:23:35Z
    by: agent-S-1102
  - to: review
    at: 2026-12-31T13:35:07Z
    by: agent-S-1102
  - to: validate
    at: 2026-12-31T13:40:22Z
    by: flai
  - to: done
    at: 2026-12-31T13:47:41Z
    by: orchestrator
blocked:
  - from: 2026-12-31T11:23:36Z
    until: 2026-12-31T13:17:23Z
    reason: awaiting the operator on TH-1780
  - from: 2026-12-31T13:18:26Z
    until: 2026-12-31T13:18:53Z
    reason: awaiting the operator on TH-1780
tags: [cli]
topics: [workflow, acceptance]
touches: [design/adrs/README.md, flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/merger.go, flai/internal/serve/resolvejob.go, flai/internal/upgrade/rebase.go, flai/internal/upgrade/rebase_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/landsync.go, flai/internal/serve/verifyjob.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/verify.go, design/system/workflow.md, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, docs/operators/runbooks/agent-container.md, design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md, design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md, flai/internal/serve/thread_sendback.go, flai/internal/threads/owner.go, flai/internal/threads/threads.go, flai/internal/threads/waiverask_test.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/internal/serve/landsync_edits.go, flai/internal/serve/landsync_edits_test.go, flai/internal/closeout/closeout.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go, docs/users/flaiover.md, design/issues/I-0620-the-work-management-convention-tells-every-agent-to-stage-and-sync-a-stopped.md]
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
  seconds: 7899
  priced_by: harness
  turns:
    - day: 2026-12-31
      test_runs: 1
      hand_edits: 1
      work: 61
  subagents:
    - type: general-purpose
      runs: 5
      calls: 73
      cost: 14.0091
      last: 2026-12-31T13:03:52Z
    - type: verifier
      runs: 4
      calls: 46
      cost: 2.1372
      last: 2026-12-31T13:34:07Z
  models:
    - model: claude-opus-5-6
      input: 2025
      output: 276284
      cache_read: 25234418
      cache_write: 3573025
      cost: 30.3905
    - model: claude-sonnet-5-6
      input: 100
      output: 52806
      cache_read: 4098429
      cache_write: 479621
      cost: 2.1372
  strategic:
    - kind: planner
      seconds: 333
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 36457
          cache_read: 5959047
          cache_write: 390904
          cost: 5.0483
    - kind: orchestrator
      seconds: 555
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 66
          output: 371
          cache_read: 3557894
          cache_write: 383910
          cost: 5.0367
        - model: claude-sonnet-5-6
          input: 30
          output: 132
          cache_read: 2187178
          cache_write: 179062
          cost: 1.2456
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-30T12:33:08Z
  value: 75
  by: planner-S-1102
  at: 2026-12-30T13:39:50Z
forecast:
  duration: 2h9m
  delivery: 2026-12-31T14:10:00Z
  basis: "Its own forecast of 2h9m; 1st in the pull order with an in-progress limit of 1, behind S-1109."
  by: flai
  at: 2026-12-31T10:57:33Z
finalized:
  by: alex
  at: 2026-12-30T14:55:57Z
evidence:
  - criterion: The cause I-0520 describes no longer occurs, with a test that reproduces it where one fits
    commit: e3ea323d0449cb8c8d9e6d19a4c2338a63a6a131
    files: [flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/landsync_edits.go, flai/internal/serve/landsync_edits_test.go, flai/internal/harness/harness.go]
    test: "TestMergeStallGoesToTheStorysAgentWithTheStoryInReview, TestLaterStopOnTheOpenThreadStartsTheAgentOnceMore, TestCloseOutContinuesTheRebaseTheAgentSettled, TestLandSyncKeepsTheAgentsEditsAcrossTheAbort; the limit on edits to a path in conflict is confirmed on TH-1780"
    by: agent-S-1102
    at: 2026-12-31T13:35:03Z
  - criterion: "I-0520 is closed with `flai issue close I-0520 --reason` saying what fixed it"
    commit: e3ea323d0449cb8c8d9e6d19a4c2338a63a6a131
    files: [design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md]
    test: "flai issue close I-0520 --reason; flai check in the close-out at e3ea323d0"
    by: agent-S-1102
    at: 2026-12-31T13:35:03Z
---
# S-1102 A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open

## Goal

This story remediates [I-0520](../../../design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md), "A story kept in review on a rebase's stop can still reach a send-back or a stall in three edge cases ADR-0401 leaves open". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0520 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0520 is closed with `flai issue close I-0520 --reason` saying what fixed it

## Tasks
- T-4752 A rebase merge the merger can no longer settle goes to the story's agent, with the story kept in review, by an ADR
- T-4753 flai serve starts the story's agent again for a later stop written on its open Rebase stopped thread
- T-4754 flai serve's sync of a story in progress keeps the edits its agent makes while the sync runs
- T-4755 A close-out asked for while a rebase waits for the story's agent continues the rebase on the host, so an agent in a container can settle its stop
- T-4756 The design and the guides say who settles a story's stopped rebase when the merger, or the agent's container, cannot
- T-4757 I-0520 is closed with what fixed it

## Notes

Cost of delay inputs set by flai from I-0520. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-23T07:11:09Z, 7.2 days before this story).

### Planning

Planned by planner-S-1102 on 2026-12-30. The plan is summarised on TH-1780, which asks the operator to confirm the solution.

The causes, read in the code:

- **The merger can no longer settle the merge.** `branchRebase.rebase` in `flai/internal/serve/resolvejob.go` finds the rebase waiting, cannot give it to the merger, and sends the story back without asking its agent. Until a job runs, nothing looks at such a merge: `lookBehind` skips a waiting rebase, and `lookContinuations` waits for every file to be approved. A merger run that ended with a block undecided stalls the same way, since `lookRebases` starts one run per round.
- **A second stop on an open thread.** `startRebaseStopped` in `flai/internal/serve/agents_restart.go` compares the last run's start with the thread's creation.
- **An agent in a container.** `flai stream sync` refuses there, `git add` fails on the read-only `.git` (ADR-0246), `task_done` needs an open task, and the close-out `verify` asks for stops at the unfinished rebase.
- **An edit made during a sync.** `landSyncPass.run` in `flai/internal/serve/landsync.go` aborts a stopped rebase, which resets every tracked file.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `flai/internal/serve/resolvejob.go`, `agents_restart.go`, `landsync.go`, and their tests | Goal: I-0520 names the first two, and its last observation is the third's. |
| `flai/internal/serve/merger.go` and its test | Layout: the watch that asks for a merge's continuation asks for a stalled one too. |
| `flai/internal/serve/mergestall.go` and its test | Layout: new files for the judgement the watch and the job share, since `resolvejob.go` is 1026 lines. |
| `flai/internal/upgrade/rebase.go` and its test | Layout: how a merge record ends. |
| `flai/internal/serve/verifyjob.go` and its test | Co-change 17% with the seeds. Layout: it answers a close-out request. |
| `flai/internal/harness/harness.go` and its test | Co-change 15% and 12%: the prompt of a story that stays in review. |
| `flai/internal/mcpserver/verify.go` | Layout: the tool's description. |
| `design/adrs/README.md` | Design: the new ADR's index row. The ADR's own file has no number yet. |
| `design/system/workflow.md`, `design/system/strategic-agents.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md` | Design: each says who settles a stopped rebase. |
| `docs/operators/runbooks/agent-container.md` | Design: what an agent in a container can do. |
| I-0520's file and `design/issues/summary.md` | Criterion 2. |

Left out, with why:

- `flai/internal/storygit/sync.go` and `merger.go`, and `flai/cmd/stream_sync.go`, co-change up to 35% with their tests: the sync already continues a staged stop, and already tells an agent how to take over from a merger that cannot run.
- `flai/internal/serve/statejob.go` and `lane_land.go`: a story with a rebase waiting is held from the lane, so neither meets one.
- `flai/internal/sendback/sendback.go`: the thread keeps its title and kind.
- `flai/internal/itemedit/notice.go`: the sync's notice has a field for what the sync has to add.
- `design/conventions/work-management.md` and its copy in `template/`, co-change 10%: the container's way is in the agent's prompt and in the sync's refusal, as it is for closing a task.
- `docs/users/flai-reference.md`, co-change 11% to 15%: no command or flag changes.
- `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`, and `docs/operators/runbooks/change-the-board.md`: they describe a stopped rebase in general, and not the cases this story changes. T-4756 searches them again.

Forecast 2h9m: flai's figure, unchanged. S-1081 and S-1073, smaller fixes in the same code, took about 1h30m of agent time each. S-1029, which built this behaviour, took 4h38m. This story has four code changes, an ADR, and six documents, so it falls between them.

Cost of delay 75 USD a week: flai's figure, unchanged. A verifier's review found the cases by reading the code, and the issue records no story stopped by them. The figure is an estimate, and nothing measured moves it.

No `after`: the story reads no other open story's output. No folder touch.
- 2026-12-31T13:40:22Z: moved to validate: approved by orchestrator at 2026-12-31T13:39:30Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: e3ea323d0449cb8c8d9e6d19a4c2338a63a6a131
- Lane: S-1102-20261231T134023Z
- Enqueued verified: e3ea323d0449cb8c8d9e6d19a4c2338a63a6a131
- At: 2026-12-31T13:47:41Z

Verdict: both criteria are met at commit e3ea323d0449cb8c8d9e6d19a4c2338a63a6a131, the head of story/S-1102; its close-out passed there, and all 36 changed files are under the story's touches.

- 1: flai/internal/serve/mergestall.go, flai/internal/serve/mergestall_test.go, flai/internal/serve/merger.go, flai/internal/serve/resolvejob.go, flai/internal/upgrade/rebase.go, flai/internal/upgrade/rebase_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go, flai/internal/serve/verifyjob.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/landsync.go, flai/internal/serve/landsync_edits.go, flai/internal/serve/landsync_edits_test.go
- 2: design/issues/I-0520-a-story-kept-in-review-on-a-rebase-s-stop-can-still-reach-a-send-back-or-a.md, design/issues/summary.md
