---
id: S-1071
type: story
nature: remediation
title: A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section
status: done
parent: E-0043
owner: alex
created: 2026-12-28T23:35:23Z
updated: 2026-12-29T23:43:08Z
transitions:
  - to: ready
    at: 2026-12-29T08:09:11Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T10:15:14Z
    by: agent-S-1071
  - to: review
    at: 2026-12-29T23:01:16Z
    by: agent-S-1071
  - to: validate
    at: 2026-12-29T23:23:14Z
    by: flai
  - to: done
    at: 2026-12-29T23:43:08Z
    by: orchestrator
blocked:
  - from: 2026-12-29T11:00:09Z
    until: 2026-12-29T11:00:20Z
    reason: awaiting the operator on TH-1708
  - from: 2026-12-29T11:02:26Z
    until: 2026-12-29T11:13:13Z
    reason: awaiting the operator on TH-1708
  - from: 2026-12-29T11:13:27Z
    until: 2026-12-29T13:28:48Z
    reason: awaiting the operator on TH-1708
  - from: 2026-12-29T13:41:28Z
    until: 2026-12-29T17:25:56Z
    reason: awaiting the operator on TH-1708
  - from: 2026-12-29T17:36:06Z
    until: 2026-12-29T18:44:10Z
    reason: awaiting the operator on TH-1716
tags: []
topics: [dashboard, agents]
touches: [flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/cmd/refusal_test.go, flai/cmd/root.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/usage.go, flai/internal/serve/agents_launch.go, flai/internal/serve/restart.go, flai/internal/serve/agents_test.go, flai/internal/serve/start_test.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_describe_test.go, flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, design/components/flaiover/src/lib/components/Refusal.examples.json, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md, design/issues/summary.md, flaiover/src/lib/components/WorktreeUncommitted.svelte, flaiover/src/lib/components/WorktreeUncommitted.svelte.test.ts, design/issues/I-0543-flaiover-s-writes-test-of-the-built-flai-fails-at-random-with-the-run-could-not.md, flai/internal/serve/agents_restart_test.go, design/issues/I-0576-two-tests-of-an-agent-started-on-the-operator-s-reply-fail-on-main-since-the.md, flai/internal/serve/analyze.go, flai/internal/serve/curate.go, flai/internal/serve/merger.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/PlanAction.svelte, flaiover/src/lib/components/PlanAction.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, design/issues/I-0579-flai-plan-analyze-curate-role-run-and-serve-orchestrator-start-drop-the-actions.md, design/issues/I-0581-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/components/flaiover/src/lib/components/ShellStep.examples.json, flaiover/src/lib/actions.test.ts, flaiover/src/lib/actions.ts, flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/ActionButton.svelte.test.ts, flaiover/src/lib/components/ShellStep.svelte, flaiover/src/lib/shellstep.ts, design/issues/I-0582-a-refused-retry-on-a-story-s-page-shows-nothing-when-the-agent-host-action-was.md]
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
  seconds: 20762
  priced_by: harness
  turns:
    - day: 2026-12-29
      ceremony: 2
      test_runs: 31
      work: 219
  subagents:
    - type: verifier
      runs: 7
      calls: 92
      cost: 4.5178
      last: 2026-12-29T22:43:35Z
  models:
    - model: claude-opus-5-6
      input: 8848
      output: 233116
      cache_read: 53029969
      cache_write: 2099008
      cost: 32.0946
    - model: claude-sonnet-5-6
      input: 198
      output: 102900
      cache_read: 10034207
      cache_write: 993996
      cost: 4.5178
  strategic:
    - kind: planner
      seconds: 272
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 40
          output: 30543
          cache_read: 5610729
          cache_write: 381652
          cost: 4.7864
    - kind: orchestrator
      seconds: 344
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 79
          output: 568
          cache_read: 3127678
          cache_write: 448193
          cost: 4.2676
        - model: claude-sonnet-5-6
          input: 2
          output: 3
          cache_read: 163362
          cache_write: 2149
          cost: 0.0892
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-28T23:35:23Z
  value: 50
  by: planner-S-1071
  at: 2026-12-28T23:40:18Z
forecast:
  duration: 1h23m
  delivery: 2026-12-29T11:49:00Z
  basis: "Its own forecast of 1h23m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1063 and S-1065."
  by: flai
  at: 2026-12-29T10:14:58Z
finalized:
  by: orchestrator
  at: 2026-12-28T23:41:44Z
evidence:
  - criterion: The cause I-0562 describes no longer occurs, with a test that reproduces it where one fits
    commit: fb924345099b75994ee69eec645cd4735b7a6bef
    files: [flai/internal/actions/refusal.go, flai/cmd/root.go, flai/internal/hostapi/writes_outcome.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/restart.go, flai/internal/serve/usage.go, flai/cmd/serve_actions_test.go, flai/internal/serve/start_test.go, flaiover/src/lib/shellstep.ts, flaiover/src/lib/refusal.ts, flaiover/src/lib/actions.ts, flaiover/src/lib/components/ShellStep.svelte, flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/ActionButton.svelte]
    test: "TestAStartWithoutItsKeySaysWhyTheKeyStaysInAShell (flai/cmd) reproduces it end to end; TestEveryAgentsFailedStartKeepsItsStepKeptToAShell (flai/internal/serve); the I-0562 cases of the dashboard's component tests; flai verify passed every step at c80d7bb66"
    by: agent-S-1071
    at: 2026-12-29T23:00:49Z
  - criterion: "I-0562 is closed with `flai issue close I-0562 --reason` saying what fixed it"
    commit: fb924345099b75994ee69eec645cd4735b7a6bef
    files: [design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md, design/issues/summary.md]
    test: "I-0562 reads status: closed with its closing line; flai check --strict passed in the close-out at c80d7bb66"
    by: agent-S-1071
    at: 2026-12-29T23:00:50Z
---
# S-1071 A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section

## Goal

This story remediates [I-0562](../../../design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md), "A refusal written in Go carries only actions, so a step kept in a shell cannot carry the operators guide's reason and section". The issue recommends this solution:

Let a Go error carry a shell-only step beside its words: a reason, the operators guide's words for why the step stays in a shell, and the guide's section, through a constructor in `flai/internal/actions` next to `WithActions`. Then `cmd/root.go`'s fatal event names them as it names `actions`, and the host API's `outcome` (`writes_outcome.go`) copies them into the refusal's `data.reason` and `data.guide`, as `offerTurnOn` does for a host action that is off. Hold the reasons to the shell list as `shellReasons` is held. Then `providerKeys` (B43) and `spendOf` (B75) carry the key row's reason, and `startAllowed` (B45) carries auto-approve's, and the dashboard's Refusal shows them with the guide's link.

## Acceptance criteria
- [x] The cause I-0562 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0562 is closed with `flai issue close I-0562 --reason` saying what fixed it

## Tasks
- T-4585 A Go error carries a shell-only step's reason and guide section, which the fatal event names and the host API's refusal returns
- T-4586 The dashboard's Refusal draws a shell-only step beside a refusal's buttons, and only for a refusal that names the guide
- T-4587 The key refusals and the auto-approve part of startAllowed carry the guide's reason, from flai serve to agent.start's and agent.restart's answer
- T-4588 A refused Start agent or Retry on the story's page and on Activity draws the refusal's buttons, reason, and Why under its words
- T-4589 The design and the user guides say a refusal may carry a step kept in a shell, and I-0562 is closed
- T-4633 A failed start of the planner, analyzer, curator, orchestrator, merger, or a project role keeps its step kept to a shell, and its page draws it
- T-4634 The board's card menu draws a refused start's reason, and Activity gives one step one button
- T-4635 An action's button draws the reason and Why of a step kept to a shell when flai refuses it
- T-4636 A role's page drops an old refusal as soon as the operator asks again

## Notes

Cost of delay inputs set by flai from I-0562. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-28T23:33:40Z, 0 days before this story; under one cycle counts as one).

### Planning

Planned by planner-S-1071 on 2026-12-28, against main and S-1056's branch at 63ccee600.

What the code does beyond what the issue says:

- `refusalCase` in `flaiover/src/lib/refusal.ts` draws a refusal's actions or its shell-only step, never both. `startAllowed`'s refusal needs both, so T-4586 changes it.
- `refusalCase` reads any `reason` as the guide's. flai's own refusals have a `reason` too, so T-4586 asks for the `guide`.
- No place that starts an agent draws `Refusal`. `StoryAgent.svelte` and `ActivityView.svelte` keep only the refusal's words, so the reason, and S-1056's buttons, would still not show. T-4588 changes both.
- `startFailed` keeps an error's steps only when it has actions, and `providerKeys`' has none, so T-4587 changes that.
- `spendOf`'s error reaches no refusal: flai serve logs it, and `usage.measure` lists it under `unread`. T-4587 has the error carry the reason and shows it nowhere new.

Touches, where each came from. The story declared none.

| Touches | Source |
|---------|--------|
| `refusal.go` in `flai/internal/actions` and `flai/cmd`, `root.go`, `writes_outcome.go`, `agents_start.go`, `agents.go`, `usage.go` | Goal: the files and functions the issue names |
| `agents_launch.go`, `restart.go`, `serve_agent_run.go` | Layout: how a failed start's error reaches the fatal event. `failedActs` is in S-1056's version of them |
| The Go tests beside those, with `gateway_test.go` and `writes_describe_test.go` | Layout and `flai touches suggest --refs`: they call the changed functions or test the host API's agent methods. `agents_test.go` is also the first co-change, 28% |
| `refusal.ts`, `Refusal.svelte`, their tests, and `Refusal.examples.json` | Goal and layout |
| `StoryAgent.svelte`, `ActivityView.svelte`, and their tests | Layout: the story's page and Activity call `agent.start` and `agent.restart` |
| `flai-cli.md`, `flaiover-dashboard.md`, `docs/users/flai.md`, `docs/users/flaiover.md` | Design: they describe these refusals. The first and third are co-changes too |
| I-0562's file and `design/issues/summary.md` | Criterion 2 |

Not taken:

- `docs/operators/index.md` and `docs/operators/settings.md`: the guide's rows are the source of the reasons, and no setting changes.
- `docs/users/flai-reference.md` and `flai/cmd/serve_actions.go`: no command's help changes.
- `flai/internal/hostapi/writes_test.go`: it reads `shellReasons` and `shellGuide`, which keep their names.
- `flai/internal/serve/claudecheck.go`: it calls `providerKeys` for a check that answers no refusal.
- `AcceptFindings.svelte` and `Review.svelte`: they call `refusalCase`, whose answers stay the same for a refusal with actions.
- The board's page: its notice draws one line of text for any refused write.

No folder touch.

`after`: S-1056. This story reads its versions of `providerKeys`, `spendOf`, `startAllowed`, `failedActs`, and `agentNow`, and I-0562's own file, which is on S-1056's branch alone until it is accepted. S-1072 changes `StoryAgent.svelte` and `agents_launch.go` for the launcher's waiting text. Neither reads the other's output.

Tasks in three layers: T-4585 and T-4586; then T-4587 and T-4588; then T-4589. The Go tasks and the dashboard tasks each run in a chain, since each pair shares packages or test tiers (D-0690, D-0732).

Figures:

- Forecast 1h23m, as `flai forecast` works it out at size 36 (2 criteria, 34 touches). It stands: S-1036, which built `Refusal` and put it on the dashboard's pages, took 1h17m of agent work. Before the touches were written it said 6m, at size 2. Delivery is flai's.
- Cost of delay 50 USD a week, as `flai cod` works it out from 20m of time lost per cycle at `planning.hour_rate` 150. It stands. The input rests on one occurrence, so a second would raise it.
- 2026-12-29T23:23:14Z: moved to validate: approved by orchestrator at 2026-12-29T23:22:30Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: fb924345099b75994ee69eec645cd4735b7a6bef
- Lane: S-1071-20261229T232315Z
- Enqueued verified: fb924345099b75994ee69eec645cd4735b7a6bef
- At: 2026-12-29T23:43:08Z

Verdict: both criteria are met and nothing blocks landing; the close-out passed every step at fb924345099b75994ee69eec645cd4735b7a6bef.

- 1: flai/internal/actions/refusal.go, flai/internal/actions/refusal_test.go, flai/cmd/root.go, flai/cmd/refusal_test.go, flai/cmd/serve_actions_test.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_launch.go, flai/internal/serve/restart.go, flai/internal/serve/usage.go, flai/internal/serve/agents_test.go, flai/internal/serve/start_test.go, flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/shellstep.ts, flaiover/src/lib/actions.ts, flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, flaiover/src/lib/components/ShellStep.svelte, flaiover/src/lib/components/ActionButton.svelte, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/ActivityView.svelte
- 2: design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md, design/issues/summary.md
