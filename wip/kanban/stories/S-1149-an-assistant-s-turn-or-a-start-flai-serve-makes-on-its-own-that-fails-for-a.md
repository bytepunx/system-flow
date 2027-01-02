---
id: S-1149
type: story
nature: remediation
title: An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why
status: ready
owner: alex
created: 2027-01-02T08:59:07Z
updated: 2027-01-02T10:42:26Z
transitions:
  - to: ready
    at: 2027-01-02T10:42:26Z
    by: orchestrator
tags: [cli, flaiover]
topics: [assistant, agents, dashboard]
touches: [flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_start.go, flai/internal/serve/restart.go, flai/internal/serve/agents_test.go, flai/internal/serve/start_test.go, flai/cmd/serve_actions_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/assistant/assistant.go, flai/internal/assistant/store.go, flai/internal/assistant/assistant_test.go, flai/internal/assistant/store_test.go, flaiover/src/lib/activity.ts, flaiover/src/lib/activity.test.ts, flaiover/src/lib/actions.ts, flaiover/src/lib/actions.test.ts, flaiover/src/lib/shellstep.ts, flaiover/src/lib/components/HostAgentNotice.svelte, flaiover/src/lib/components/HostAgentNotice.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/routes/activity/+page.svelte, flaiover/src/routes/activity/activity.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/assistant.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantChat.examples.json, design/system/flai-cli.md, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0581-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md, design/issues/summary.md]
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
      seconds: 741
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 202
          output: 101897
          cache_read: 22665427
          cache_write: 392673
          cost: 1.5463
        - model: claude-opus-5-6
          input: 42
          output: 27382
          cache_read: 4494276
          cache_write: 277764
          cost: 3.6688
    - kind: orchestrator
      seconds: 126
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 354
          cache_read: 1459713
          cache_write: 176827
          cost: 2.0802
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2027-01-02T08:59:07Z
  value: 37.5
  by: planner-S-1149
  at: 2027-01-02T10:40:12Z
forecast:
  duration: 1h50m
  delivery: 2027-01-04T03:13:00Z
  basis: "flai's median over 19 done remediation stories in the large band, 150 s per unit of size times 44; S-1072, which recorded a failed start's actions along the same path, took 1h54m."
  by: planner-S-1149
  at: 2027-01-02T10:40:12Z
finalized:
  by: orchestrator
  at: 2027-01-02T10:41:52Z
---
# S-1149 An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why

## Goal

This story remediates [I-0581](../../../design/issues/I-0581-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md), "An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0581 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0581 is closed with `flai issue close I-0581 --reason` saying what fixed it

## Tasks
- T-4978 Every failed start's run records the step kept to a shell its error carries, and agent.status serves it
- T-4979 A turn of the assistant that could not be started records the step kept to a shell on its run and on flai's message in the conversation
- T-4980 Wherever the dashboard says why a run could not be started, it draws the step kept to a shell, with its reason and Why
- T-4981 The assistant's chat draws the step kept to a shell under a turn that failed for it, and I-0581 is closed

## Notes

Cost of delay inputs set by flai from I-0581. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T20:34:53Z, 3.5 days before this story; under one cycle counts as one).

### Planning

**Cause, read in the code.** The error of a start that fails for an unset key carries the operators guide's reason and section (`actions.ShellKey`, from `providerKeys` in `flai/internal/serve/agents_start.go`). The launcher keeps that error in memory alone, for the refusal of whoever asked for the start. The run it records keeps the error's words and, for a story's agent, its actions. `assistantStarter.Run` in `flai/internal/serve/assistant.go` keeps the words alone, on the run and in the conversation.

**Solution.** A run records the step beside its words, as S-1072 had it record its actions, and flai's message that a turn failed carries the same. The dashboard draws it with the component that refusals already use, `ShellStep.svelte`. The issue proposes this itself. The same path covers a start refused for `auto-approve`, whose error carries a step too. No ADR is needed: the two fields are additions, and the words stay as they are.

**Left as it is.** A strategic agent's run still records no actions, and a thread's entry carries no such step, since the issue names neither.

**Touches.** The story declared none.

- Goal, from what the issue names: `flai/internal/serve/assistant.go`, the run in `flai/internal/serve/agents.go`, the issue's file, and `design/issues/summary.md`.
- Layout, Go: `flai/internal/actions/refusal.go`, which holds the step; `agents_start.go`, `agents_state.go`, and `restart.go` in `flai/internal/serve`, which record, copy, and clear what a failed run carries; `assistant.go` and `store.go` in `flai/internal/assistant`, which make and store a conversation's message; and the tests beside them, with `flai/cmd/serve_actions_test.go` for what `agent.status` serves.
- Layout, dashboard: every component and page that says why a run failed, `$lib/activity.ts`, `$lib/actions.ts`, `$lib/shellstep.ts`, and `$lib/assistant.ts`, which hold the types and read them, their tests, and the examples of `AssistantChat`. An explorer's search of the draw sites gave the list.
- Design: `design/system/flai-cli.md`, `design/system/strategic-agents.md`, and `design/system/flaiover-dashboard.md`, which state each of these behaviors, and `docs/users/flaiover.md`, which tells the operator. Co-change lists all but the second.
- Left out of what co-change lists: the files of `flai/internal/harness` and `flai/internal/hostapi`, `flai/cmd/serve_actions.go`, and `docs/users/flai-reference.md`, since runs and messages pass through whole and no command or setting changes. `plan.go` and `role.go` in `flai/internal/serve` are left out because every strategic agent's failed start goes through `keepFailure`. `serve.go`, `start.go`, `agents_launch.go`, and `container_test.go` there hold nothing that changes.

**Forecast.** flai's 1h50m stands. S-1072, which took a failed start's actions along the same path to the dashboard, took 1h54m of agent time. S-1071, which made the step itself, took longer, 5h46m, over 64 touches.

**Cost of delay.** flai's 37.50 USD a week stands: 15 minutes lost per weekly cycle at 150 USD an hour. It rests on one occurrence, which a review found and no operator reported.

**After.** None. S-1148 changes `flai/internal/serve/assistant.go` too, where it gives a cut turn its cause. S-1122 and S-1128 move some of the same files to packages of their own. None writes anything this story reads.
