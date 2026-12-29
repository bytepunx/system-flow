---
id: S-1072
type: story
nature: remediation
title: The launcher's waiting text is one string, so the step it names for a story, such as Retry, cannot be drawn as a button
status: done
parent: E-0043
owner: alex
created: 2026-12-28T23:35:27Z
updated: 2026-12-29T10:53:20Z
transitions:
  - to: ready
    at: 2026-12-29T08:09:10Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T08:09:21Z
    by: agent-S-1072
  - to: review
    at: 2026-12-29T10:02:54Z
    by: system-flow
  - to: validate
    at: 2026-12-29T10:35:49Z
    by: flai
  - to: done
    at: 2026-12-29T10:53:20Z
    by: orchestrator
tags: []
topics: [dashboard, agents]
touches: [flai/internal/serve/agents_state.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/agents_test.go, flai/internal/serve/container_test.go, flai/internal/serve/mcpwait_test.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/hostapi.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0563-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md, design/issues/summary.md, flai/internal/serve/restart.go]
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
  seconds: 6819
  priced_by: harness
  turns:
    - day: 2026-12-29
      work: 87
  subagents:
    - type: general-purpose
      runs: 5
      calls: 39
      cost: 2.3107
      last: 2026-12-29T08:47:02Z
    - type: verifier
      runs: 1
      calls: 7
      cost: 0.4327
      last: 2026-12-29T09:37:24Z
  models:
    - model: claude-opus-5-6
      input: 2005
      output: 112439
      cache_read: 20893301
      cache_write: 1544125
      cost: 15.9291
    - model: claude-sonnet-5-6
      input: 16
      output: 10789
      cache_read: 475876
      cache_write: 110884
      cost: 0.4327
  strategic:
    - kind: planner
      seconds: 272
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 34
          output: 30715
          cache_read: 4665724
          cache_write: 386344
          cost: 4.6383
    - kind: orchestrator
      seconds: 337
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 66
          output: 477
          cache_read: 2284473
          cache_write: 497249
          cost: 3.2807
        - model: claude-sonnet-5-6
          input: 22
          output: 131
          cache_read: 469563
          cache_write: 203423
          cost: 0.356
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-28T23:35:27Z
  value: 37.5
  by: planner-S-1072
  at: 2026-12-28T23:45:28Z
forecast:
  duration: 57m
  delivery: 2026-12-29T09:14:00Z
  basis: "Its own forecast of 57m; 3rd in the pull order with an in-progress limit of 4, behind S-1014, S-1065, S-1074 and S-1063."
  by: flai
  at: 2026-12-29T08:09:17Z
finalized:
  by: orchestrator
  at: 2026-12-28T23:47:19Z
evidence:
  - criterion: The cause I-0563 describes no longer occurs, with a test that reproduces it where one fits
    commit: 11a6720f056b83d9165f651c6fde0ec5523e9888
    files: [flai/internal/serve/agents_state.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/restart.go, flai/internal/hostapi/writes_outcome.go, flai/cmd/serve_actions.go, flaiover/src/lib/activity.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/HostAgentNotice.svelte]
    test: "TestATriedStorysReasonCarriesItsRestart reproduces I-0563; TestAgentStatusServesTheActionsOfAWaitAndAFailedStart and StoryAgent.svelte.test.ts 'the steps flai names' show it served and drawn; the close-out passed at this commit"
    by: agent-S-1072
    at: 2026-12-29T10:02:46Z
  - criterion: "I-0563 is closed with `flai issue close I-0563 --reason` saying what fixed it"
    commit: 11a6720f056b83d9165f651c6fde0ec5523e9888
    files: [design/issues/I-0563-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md, design/issues/summary.md]
    test: "flai issue close I-0563 with its reason: status closed, and flai check passed in the close-out"
    by: agent-S-1072
    at: 2026-12-29T10:02:46Z
---
# S-1072 The launcher's waiting text is one string, so the step it names for a story, such as Retry, cannot be drawn as a button

## Goal

This story remediates [I-0563](../../../design/issues/I-0563-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md), "The launcher's waiting text is one string, so the step it names for a story, such as Retry, cannot be drawn as a button". The issue recommends this solution:

Keep the launcher's waiting reasons per story, each with the actions it names, in `AgentState` (`flai/internal/serve/agents_state.go`), beside the joined `Waiting` string old readers use. Have `agents.status` serve them, and have the story page draw a story's reason through Refusal or Actions. Then `tried` (B46) carries `actions.RestartAgent(story)`. Do the same for a failed run's recorded error, so that `heldOrphan`'s carries it too.

## Acceptance criteria
- [x] The cause I-0563 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0563 is closed with `flai issue close I-0563 --reason` saying what fixed it

## Tasks
- T-4590 The launcher keeps each reason a ready story waits with its stories and the actions its words name, beside the joined waiting text
- T-4591 The story's page draws a waiting reason's and a failed start's actions as buttons under their words
- T-4592 A story's run whose start failed records the actions its error carries, and a held start its flai serve left carries Restart the agent
- T-4593 The board's agent notice lists each waiting reason with its actions, and draws a failed start's under its words
- T-4594 agent.status serves the waiting reasons, and each action on them and on a failed run, with the host action it needs and whether that is on
- T-4595 The design and the dashboard guide describe a waiting reason's and a failed start's buttons, and I-0563 is closed

## Notes

Cost of delay inputs set by flai from I-0563. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-28T23:33:43Z, 0 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1072 on 2026-12-28, against main and S-1056's branch at 63ccee600.

What the code does beyond what the issue says:

- The reason `tried` gives never shows on the story's page. `StoryAgent.svelte` reads the waiting text only for a story with no agent run, and `tried` is about one that has had a run. The text shows on the board, in `HostAgentNotice.svelte`, with no button, so T-4593 changes the notice too.
- The story's page draws its own **Retry** for a failed run. T-4591 leaves out an action that repeats it.
- A story the host's budget state holds is told to use **Clear the hold**, which is a button only elsewhere. T-4590 gives that reason `actions.ClearHold`.
- The actions of a failed start, such as **Start the MCP server**, reach only the answer to the operator's own start. T-4592 records them on the run, so a start flai serve made shows them too.
- `Actions.svelte` takes an action with no `enabled` as one that may run, so T-4594 serves each with its host action.
- The issue's `agents.status` is the host API's `agent.status`.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `agents_state.go`, `agents_launch.go`, `StoryAgent.svelte` | Goal: the files the issue names, and the page it asks for |
| `agents_start.go`, `agents.go` | Goal and layout: `startFailed`, `heldOrphan`, and `AgentRun`. `agents.go` is a co-change too, 31% |
| `serve_actions.go`, `hostapi.go`, `writes_outcome.go` | Layout: they build and describe what `agent.status` answers, and serve an action |
| `HostAgentNotice.svelte`, `activity.ts` | Layout: the other reader of the waiting text, and the types both read |
| `agents_launch_test.go`, `agents_test.go`, `container_test.go`, `mcpwait_test.go`, `serve_actions_test.go`, and the dashboard's three tests | Layout: each tests a changed function. `serve_actions_test.go` is the first co-change, 48% |
| `flai-cli.md`, `flaiover-dashboard.md`, `docs/users/flaiover.md` | Design: they describe the launcher's words, rows B46 and B125, and the board's notice |
| I-0563's file and `design/issues/summary.md` | Criterion 2 |

Not taken:

- `flai/internal/serve/restart.go`: `StartNow`'s refusal keeps `failedActs`, which S-1071 changes.
- `flai/internal/hostapi/writes.go`, `writes_test.go`, and `settings.go`: no write, and no setting, changes.
- `docs/users/flai.md`, `docs/operators/index.md`, `docs/operators/settings.md`, and `docs/users/flai-reference.md`: no command, setting, or words of a reason change.
- `ActivityView.svelte`: it lists stories by their narratives and shows **Retry**; it does not read the waiting text.
- `flaiover/src/lib/server/agent.ts` and the board's page: `/api/host-agent` passes flai's answer on whole, and the notice takes it as it does now.

No folder touch.

`after`: S-1056. This story reads its `actions.RestartAgent`, its words in `tried` and `heldOrphan`, and I-0563's own file, which is on S-1056's branch alone until it is accepted. S-1071 changes `agents_start.go`, `StoryAgent.svelte`, and `writes_outcome.go` as well, and neither story reads the other's output.

Tasks in four layers: T-4590 and T-4591; then T-4592 and T-4593; then T-4594; then T-4595. The Go tasks and the dashboard tasks each run in a chain, since each pair shares a package or test tiers (D-0690, D-0732). The two chains share the JSON shape that T-4591 states.

Figures:

- Forecast 57m, as `flai forecast` works it out at size 25 (2 criteria, 23 touches). It stands: the plan is six tasks over two packages of Go and two components, less than S-1071, which it puts at 1h23m. Before the touches were written it said 6m, at size 2. Delivery is flai's.
- Cost of delay 37.50 USD a week, as `flai cod` works it out from 15m of time lost per cycle at `planning.hour_rate` 150. It stands. The input rests on one occurrence, so a second would raise it.
- 2026-12-29T10:35:49Z: moved to validate: approved by orchestrator at 2026-12-29T10:04:58Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 2b1c81b3d41ca4ff50fdf99a15377e26195b766c
- Lane: S-1072-20261229T103551Z
- Enqueued verified: 11a6720f056b83d9165f651c6fde0ec5523e9888
- At: 2026-12-29T10:53:20Z

Verdict: accept. Both criteria are met at 11a6720f056b83d9165f651c6fde0ec5523e9888, whose flai verify passed every step.

- 1: flai/internal/serve/agents_state.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/restart.go, flai/cmd/serve_actions.go, flai/internal/hostapi/writes_outcome.go, flaiover/src/lib/activity.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/HostAgentNotice.svelte, flai/internal/serve/agents_test.go, flai/internal/serve/container_test.go, flai/internal/serve/mcpwait_test.go, flai/cmd/serve_actions_test.go, flaiover/src/lib/activity.test.ts, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts
- 2: design/issues/I-0563-the-launcher-s-waiting-text-is-one-string-so-the-step-it-names-for-a-story-such.md, design/issues/summary.md
