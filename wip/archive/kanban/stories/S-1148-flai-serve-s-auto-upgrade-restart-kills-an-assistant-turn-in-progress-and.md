---
id: S-1148
type: story
nature: remediation
title: flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator
status: done
owner: alex
created: 2027-01-02T08:59:06Z
updated: 2027-01-02T12:54:43Z
transitions:
  - to: ready
    at: 2027-01-02T10:29:54Z
    by: orchestrator
  - to: in-progress
    at: 2027-01-02T11:38:57Z
    by: agent-S-1148
  - to: review
    at: 2027-01-02T12:38:44Z
    by: agent-S-1148
  - to: validate
    at: 2027-01-02T12:47:38Z
    by: flai
  - to: done
    at: 2027-01-02T12:54:43Z
    by: orchestrator
tags: [cli]
topics: [assistant, agents]
touches: [design/adrs/README.md, design/system/strategic-agents.md, design/system/flai-cli.md, flai/internal/serve/upgrade.go, flai/internal/serve/upgrade_test.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/serve/serve.go, docs/operators/index.md, docs/users/flai.md, docs/users/flaiover.md, design/issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md, design/issues/summary.md, design/adrs/0441-the-auto-upgrade-waits-for-the-assistant-s-turns-from-the-dashboard-as-it-waits.md, flai/internal/serve/kluster_requests.go, flai/internal/serve/kluster_requests_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, docs/operators/runbooks/update.md, design/issues/I-0662-an-assistant-turn-s-start-and-end-write-no-agent-event-to-the-inbox-s-event-log.md, design/system/kluster.md, flai/internal/closeout/closeout.go, flai/internal/hostapi/kluster.go, flai/internal/kluster/request.go, flai/internal/mcpserver/kluster.go, flai/internal/mcpserver/verify.go, design/system/workflow.md]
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
  seconds: 3596
  priced_by: harness
  turns:
    - day: 2027-01-02
      test_runs: 10
      work: 43
  subagents:
    - type: verifier
      runs: 3
      calls: 21
      cost: 1.139
      last: 2027-01-02T12:33:05Z
  models:
    - model: claude-opus-5-6
      input: 1845
      output: 73750
      cache_read: 11031852
      cache_write: 643082
      cost: 8.8334
    - model: claude-sonnet-5-6
      input: 52
      output: 26624
      cache_read: 1556234
      cache_write: 286821
      cost: 1.139
  strategic:
    - kind: planner
      seconds: 237
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 34
          output: 26723
          cache_read: 3872496
          cache_write: 303324
          cost: 3.7357
    - kind: orchestrator
      seconds: 296
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 48
          output: 512
          cache_read: 2297289
          cache_write: 300854
          cost: 3.2825
        - model: claude-sonnet-5-6
          input: 16
          output: 108
          cache_read: 513509
          cache_write: 117838
          cost: 0.3108
cost_of_delay:
  inputs:
    time_lost_per_cycle: 13m
    by: flai
    at: 2027-01-02T08:59:06Z
  value: 32.5
  by: planner-S-1148
  at: 2027-01-02T10:27:26Z
forecast:
  duration: 43m
  delivery: 2027-01-02T12:41:00Z
  basis: "Its own forecast of 43m; 2nd in the pull order with an in-progress limit of 2, behind S-0997."
  by: flai
  at: 2027-01-02T11:38:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T10:29:17Z
evidence:
  - criterion: The cause I-0536 describes no longer occurs, with a test that reproduces it where one fits
    commit: 43b946b4e3163a8f44ff35a7e0eef1e1d418dd8c
    files: [flai/internal/serve/upgrade.go, flai/internal/serve/assistanthost.go, flai/internal/serve/assistant.go, flai/internal/serve/serve.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistant_test.go]
    test: "TestTheUpgradeWaitsForTheAssistantsTurns and TestATurnFlaiServeCutsOffSaysSo, which fail without the fix, and TestASendIsRefusedOnceTheHostIsAskedForTheUpgrade; flai verify passed at the head"
    by: agent-S-1148
    at: 2027-01-02T12:38:31Z
  - criterion: "I-0536 is closed with `flai issue close I-0536 --reason` saying what fixed it"
    commit: 5e94df7efe31def069369be48f21d6147c03430c
    files: [design/issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md, design/issues/summary.md]
    test: I-0536 is closed with its reason, and flai check --strict passes
    by: agent-S-1148
    at: 2027-01-02T12:38:33Z
---
# S-1148 flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator

## Goal

This story remediates [I-0536](../../../design/issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md), "flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0536 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0536 is closed with `flai issue close I-0536 --reason` saying what fixed it

## Tasks
- T-4974 An ADR says the auto-upgrade waits for the assistant's turns in flai serve, and that a turn flai serve's stop cuts says so
- T-4975 The auto-upgrade waits for the assistant's turns that run in flai serve, and none starts once the host is asked
- T-4976 The operators' and users' guides say that an upgrade waits for the assistant's answer, and what a cut answer says
- T-4977 A turn that flai serve's stop cuts ends failed and names flai serve and the upgrade, never the operator, and I-0536 is closed

## Notes

Cost of delay inputs set by flai from I-0536. time_lost_per_cycle 13m: 15m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:41:29Z, 8.7 days before this story).

### Planning

**Cause, read in the code.** `jobDrain` in `flai/internal/serve/upgrade.go` counts the jobs of the verify and kluster passes, and no assistant's turn. A turn the dashboard sends is a child of flai serve, under the project's context. When the upgrade restarts flai serve, that context ends, and `waitTurn` in `flai/internal/serve/assistant.go` stops the turn. `turnEnded` takes every such end for the operator's and writes `stopped by the operator at <time>`.

**Solution.** The upgrade waits for running turns, within the 45 minutes it waits for jobs, and a turn that flai serve's stop still cuts says so and names the upgrade. The issue offers waiting or resuming the turn after the restart. The plan waits: the turn then loses nothing, and a turn resumed on its own could repeat what it had already done. The operator can still send a message while the upgrade waits, and is refused only while the host installs the release.

**Touches.** The story declared none.

- Goal, from what the issue names: `flai/internal/serve/assistant.go`, `flai/internal/serve/upgrade.go`, the issue's file, and `design/issues/summary.md`.
- Layout: `flai/internal/serve/assistanthost.go`, which starts the dashboard's turns, `flai/internal/serve/serve.go`, which makes the drain and each project's context, and the three test files beside the code.
- Design: `design/system/strategic-agents.md`, which states how a turn runs and ends, and `design/adrs/README.md` for the new ADR, whose own file has no name yet.
- Co-change, from `flai touches suggest` on the code: `design/system/flai-cli.md`, which states what the upgrade waits for.
- A search of the guides for the same behavior: `docs/operators/index.md`, `docs/users/flai.md`, and `docs/users/flaiover.md`.
- Left out of what co-change lists: the files of `flai/cmd`, `flai/internal/harness`, and `flai/internal/hostapi`, and `docs/users/flai-reference.md`, since no command, setting, or host method changes. `flai/internal/serve/agents_test.go` is left out because `stopped()` in `flai/internal/serve/agents.go` stays as it is. Nothing under `flaiover/src` changes, since the chat already shows the reason flai gives for a failed turn.

**Forecast.** flai's 43m stands. S-0990, S-1095, S-1097, S-1098, S-1104, and S-1107, earlier fixes of about the same size, took 39 to 54 minutes of agent time.

**Cost of delay.** flai's 32.50 USD a week stands: 13 minutes lost per weekly cycle at 150 USD an hour. It rests on one occurrence.

**After.** None. S-1119 and S-1128 move some of the same files to packages of their own, and neither writes anything this story reads.
- 2027-01-02T12:47:38Z: moved to validate: approved by orchestrator at 2027-01-02T12:46:30Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: e1d770f0b70c3c98717bc5b9033144610a2c5fb7
- Lane: S-1148-20270102T124739Z
- Enqueued verified: 43b946b4e3163a8f44ff35a7e0eef1e1d418dd8c
- At: 2027-01-02T12:54:43Z

Verdict: both criteria are met at 43b946b4e3163a8f44ff35a7e0eef1e1d418dd8c; the findings are minor and none leaves a criterion unmet.

- 1: flai/internal/serve/upgrade.go, flai/internal/serve/assistanthost.go, flai/internal/serve/serve.go, flai/internal/serve/assistant.go, flai/internal/serve/assistanthost_test.go, flai/internal/serve/assistant_test.go
- 2: design/issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md, design/issues/summary.md
