---
id: S-1073
type: story
nature: remediation
title: StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action
status: backlog
parent: E-0043
owner: alex
created: 2026-12-28T23:35:28Z
updated: 2026-12-29T00:53:55Z
transitions: []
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
  source: sum
  seconds: 0
  models: []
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
      seconds: 69
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 108
          cache_read: 561100
          cache_write: 95165
          cost: 0.7677
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-28T23:35:28Z
  value: 12.5
  by: planner-S-1073
  at: 2026-12-28T23:49:34Z
forecast:
  duration: 44m
  delivery: 2026-12-29T18:04:00Z
  basis: "Its own forecast of 44m; 32nd in the pull order with an in-progress limit of 4, behind S-1014, S-1056, S-1057, S-1061, S-1076, S-1065, S-1069, S-1077, S-1070, S-1066, S-0241, S-1068, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1063, S-1067, S-1071 and S-1072."
  by: flai
  at: 2026-12-29T00:53:55Z
finalized:
  by: orchestrator
  at: 2026-12-28T23:51:50Z
---
# S-1073 StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action

## Goal

This story remediates [I-0564](../../../design/issues/I-0564-storyagentcanrun-s-reasons-tell-the-operator-to-run-flai-serve-enable-agent-and.md), "StoryAgentCanRun's reasons tell the operator to run flai serve enable agent and flai serve agent restart, with no action". The issue recommends this solution:

Have `StoryAgentCanRun` in `flai/internal/serve/resolvejob.go` return an error, or its reason with actions: `actions.TurnOn("agent")` for the agent host action being off, and `actions.RestartAgent(story)` for a stopped agent. Its words then name the buttons and no command, as S-1056 did for `Start`, `Restart`, and `Commit`. Carry the actions through its callers, the Rebase and resolve job and `flai accept`'s stop (`cmd/accept_stop.go`), to the refusal the dashboard shows. Widen S-1047's guard to read these reasons.

## Acceptance criteria
- [ ] The cause I-0564 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0564 is closed with `flai issue close I-0564 --reason` saying what fixed it

## Tasks
- T-4596 StoryAgentCanRun answers an error that carries Turn on agent or Restart the agent, and the operator-text guard reads such reasons
- T-4597 The send-back of a Rebase and resolve job and of the validating lane's job says why the story's agent cannot be started, with its action
- T-4598 The send-back of flai accept --lane says why the story's agent cannot be started, with its action
- T-4599 The design and the guides say a send-back carries the step that lets the story's agent start, and I-0564 is closed

## Notes

Cost of delay inputs set by flai from I-0564. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-28T23:33:47Z, 0 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1073 on 2026-12-28, against main and S-1056's branch at 63ccee600.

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

Not taken:

- `flai/internal/actions`: `TurnOn` is on main, and S-1056 adds `RestartAgent`.
- `flai/internal/serve/merger.go`: `MergerCanRun`'s words name only commands of the shell list.
- `flai/internal/sendback/sendback.go`: `Thread` takes any actions already.
- Any file of `flaiover/`: a thread's entry draws its actions already.
- `docs/users/flai-reference.md`, `docs/operators/settings.md`, `docs/operators/index.md`, and `flai/internal/preview/accept.go`, all co-changes: no command's help, setting, shell-list row, or preview changes.

No folder touch.

`after`: S-1056. This story reads its `actions.RestartAgent`, and I-0564's own file, which is on S-1056's branch alone until it is accepted. S-1057, in progress, changes `resolvejob.go`, `verifyjob.go`, and their tests for the worktree's pointers. S-1071 and S-1072 change other refusals of the same kind. This story reads no output of those three.

Tasks in four layers, one each: T-4596, T-4597, T-4598, T-4599. They run in a chain because T-4596 and T-4597 change one Go package (D-0690), and T-4598 calls a function T-4597 writes.

Figures:

- Forecast 44m, as `flai forecast` works it out at size 19 (2 criteria, 17 touches). It stands: one changed answer, three send-backs, and the guard, with no work in `flaiover/`, less than S-1072 at 57m. Before the touches were written it said 6m, at size 2. Delivery is flai's.
- Cost of delay 12.50 USD a week, as `flai cod` works it out from 5m of time lost per cycle at `planning.hour_rate` 150. It stands. The input rests on one occurrence, so a second would raise it.
