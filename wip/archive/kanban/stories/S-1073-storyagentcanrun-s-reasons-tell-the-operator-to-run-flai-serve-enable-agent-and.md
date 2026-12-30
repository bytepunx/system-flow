---
id: S-1073
type: story
nature: remediation
title: StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action
status: done
parent: E-0043
owner: alex
created: 2026-12-28T23:35:28Z
updated: 2026-12-30T00:24:59Z
transitions:
  - to: ready
    at: 2026-12-29T08:09:11Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T21:59:03Z
    by: agent-S-1073
  - to: review
    at: 2026-12-29T23:27:06Z
    by: system-flow
  - to: validate
    at: 2026-12-30T00:06:33Z
    by: flai
  - to: done
    at: 2026-12-30T00:24:59Z
    by: orchestrator
tags: []
topics: [dashboard, agents]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/statejob.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/cmd/accept_stop.go, flai/cmd/accept.go, flai/cmd/root.go, flai/cmd/accept_conflict_test.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md, design/issues/summary.md]
after: [S-1056]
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
  seconds: 5291
  priced_by: harness
  turns:
    - day: 2026-12-29
      test_runs: 9
      work: 57
  subagents:
    - type: verifier
      runs: 2
      calls: 17
      cost: 0.853
      last: 2026-12-29T23:07:07Z
  models:
    - model: claude-opus-5-6
      input: 1875
      output: 65201
      cache_read: 14444938
      cache_write: 640709
      cost: 9.3262
    - model: claude-sonnet-5-6
      input: 38
      output: 18693
      cache_read: 1221911
      cache_write: 217517
      cost: 0.853
  strategic:
    - kind: planner
      seconds: 221
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 24966
          cache_read: 4784999
          cache_write: 357296
          cost: 4.3148
    - kind: orchestrator
      seconds: 415
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 37
          output: 224
          cache_read: 1707167
          cache_write: 239697
          cost: 2.39
        - model: claude-sonnet-5-6
          input: 24
          output: 110
          cache_read: 876323
          cache_write: 129794
          cost: 0.5442
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-28T23:35:28Z
  value: 12.5
  by: planner-S-1073
  at: 2026-12-28T23:49:34Z
forecast:
  duration: 1h46m
  delivery: 2026-12-30T00:13:00Z
  basis: "Its own forecast of 1h46m; 2nd in the pull order with an in-progress limit of 4, behind S-1014, S-1067, S-1071, S-1078 and S-0241."
  by: flai
  at: 2026-12-29T21:52:21Z
finalized:
  by: orchestrator
  at: 2026-12-28T23:51:50Z
evidence:
  - criterion: The cause I-0564 describes no longer occurs, with a test that reproduces it where one fits
    commit: 0a7703b54d2bfa1c1c1eefd7832fc4039a5ec62a
    files: [flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/cmd/accept_stop.go, flai/cmd/accept.go, flai/internal/serve/operator_text_test.go]
    test: "TestOperatorTextNamesNoCommandWithoutActionOrShellRow (failed on both commands before the fix), TestAgentFallbackStoryAgentCanRunNamesWhatStopsIt, TestAgentFallbackSendsTheStoryBackWhileItsAgentCannotBeStarted, TestALaneEntryRebaseNeitherCanTakeSendsTheStoryBack, TestALaneLandingSendsBackAConflictNeitherCanTake; flai verify passed at e0340a9"
    by: agent-S-1073
    at: 2026-12-29T23:26:57Z
  - criterion: "I-0564 is closed with `flai issue close I-0564 --reason` saying what fixed it"
    commit: b69d330310596699af6b4ee857e3b94fab1708e2
    files: [design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md, design/issues/summary.md]
    test: "the issue file reads status: closed with its reason, and flai check --strict passed at e0340a9"
    by: agent-S-1073
    at: 2026-12-29T23:26:57Z
---
# S-1073 StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action

## Goal

This story remediates [I-0564](../../../design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md), "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action". The issue recommends this solution:

Have `StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` return an error, or its reason with actions: `actions.TurnOn("agent")` for the agent host action being off, and `actions.RestartAgent(story)` for a stopped agent. Its words then name the buttons and no command, as S-1056 did for `Start`, `Restart`, and `Commit`. Carry the actions through its callers, the Rebase and resolve job and `flai accept`'s stop (`cmd/accept_stop.go`), to the refusal the dashboard shows. Widen S-1047's guard to read these reasons.

## Acceptance criteria
- [x] The cause I-0564 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0564 is closed with `flai issue close I-0564 --reason` saying what fixed it

## Tasks
- T-4596 StoryAgentCanRun answers an error that carries Turn on agent or Restart the agent, and the operator-text guard reads such reasons
- T-4597 The send-back of a Rebase and resolve job and of the validating lane's job says why the story's agent cannot be started, with its action
- T-4598 The send-back of flai accept --lane says why the story's agent cannot be started, with its action
- T-4599 The design and the guides say a send-back carries the step that lets the story's agent start, and I-0564 is closed

## Notes

Cost of delay inputs set by flai from I-0564. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-28T23:33:47Z, 0 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1073 on 2026-12-28, against main and S-1056's branch at 63ccee600. Revisited by planner-E-0043 on 2026-12-29, against main at edac01e15: the tasks, their layers, and the touches stand, and the forecast rises.

What the code does beyond what the issue says:

- No refusal on the dashboard shows these reasons. The Rebase and resolve job and the validating lane's job write them only in the job's log, and `flai accept --lane` only in a log line of its own. What the operator sees is the send-back's thread, so T-4597 and T-4598 put the reason and its action there.
- The step matters on that thread. `startAcceptSentBack` starts no agent on it while the agent host action is off or the operator stopped the agent's last run, and nothing on the thread says so today.
- The validating lane's job asks `StoryAgentCanRun` too, through `branchRebase.handToAgent`. The issue names two callers, and this is a third.
- `StoryAgentCanRun` has two more reasons that name commands: `flai serve start` or `flai host start`, and `flai serve project add`. Each is a row of the operators guide's shell list, so they stay.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `resolvejob.go`, `accept_stop.go`, `operator_text_test.go` | Goal: the files the issue names, and S-1047's guard |
| `verifyjob.go`, `root.go` | `flai touches suggest --refs` on `StoryAgentCanRun` and `agentCan`: they hold the function's type and its description |
| `statejob.go`, `accept.go` | Layout: the lane's send-back, and `openSentBack`, which writes the acceptance's |
| `agents_restart_test.go`, `resolvejob_test.go`, `statejob_test.go`, `accept_conflict_test.go` | `--refs`: they test or stub the changed functions. The last three are co-changes too, 9% to 12% |
| `flai-cli.md`, `flaiover-dashboard.md`, `docs/users/flai.md`, `docs/users/flaiover.md` | Design: they describe the function, the guard, the inventory, and the send-back. The first three are co-changes too |
| I-0564's file and `design/issues/summary.md` | Criterion 2 |

`flai touches suggest --refs StoryAgentCanRun` listed six files again on 2026-12-29, all among these.

Not taken:

- `flai/internal/actions`: `TurnOn` and S-1056's `RestartAgent` are both on main.
- `flai/internal/serve/merger.go`: `MergerCanRun`'s words name only commands of the shell list.
- `flai/internal/sendback/sendback.go`: `Thread` takes any actions already.
- Any file of `flaiover/`: a thread's entry draws its actions already.
- `docs/users/flai-reference.md`, `docs/operators/settings.md`, `docs/operators/index.md`, and `flai/internal/preview/accept.go`, all co-changes: no command's help, setting, shell-list row, or preview changes.

No folder touch.

`after`: S-1056, which is done. This story reads its `actions.RestartAgent`, and I-0564's own file, which came to main with it. S-1071 and S-1067, both in progress, share paths with this story, as MS-0949 and MS-0966 split them. S-1067 rewords when a send-back's thread resolves, in the same functions T-4597 changes, so read them on main as they are when this story starts. This story reads no output of either.

Tasks in four layers, one each: T-4596, T-4597, T-4598, T-4599. They run in a chain because T-4596 and T-4597 change one Go package (D-0690), and T-4598 calls a function T-4597 writes.

Figures:

- Forecast 1h46m, as `flai forecast` works it out on 2026-12-29 at size 19 (2 criteria, 17 touches), 333 s per unit over 4 done stories of this kind. It was 44m on 2026-12-28, from fewer such stories. It stands at the new figure: S-1072, the nearest story, was forecast at 57m and took 1h54m, with 23 touches. Delivery is flai's.
- Cost of delay 12.50 USD a week, as `flai cod` works it out from 5m of time lost per cycle at `planning.hour_rate` 150. It stands. The input rests on one occurrence, so a second would raise it.
- 2026-12-30T00:06:33Z: moved to validate: approved by orchestrator at 2026-12-29T23:31:11Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 90d3c861b5d250e94184b64d632487455595c1f4
- Lane: S-1073-20261230T000634Z
- Enqueued verified: e0340a91e88d85899be25b1f954a6ccc20a5a7e1
- At: 2026-12-30T00:24:59Z

Verdict: both criteria are met and nothing blocks landing; the close-out passed at e0340a91e88d85899be25b1f954a6ccc20a5a7e1.

- 1: flai/internal/serve/resolvejob.go, flai/internal/serve/statejob.go, flai/internal/serve/verifyjob.go, flai/cmd/accept_stop.go, flai/cmd/accept.go, flai/cmd/root.go, flai/internal/serve/operator_text_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/agents_restart_test.go, flai/cmd/accept_conflict_test.go
- 2: design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md, design/issues/summary.md
