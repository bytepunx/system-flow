---
id: S-1157
type: story
nature: improvement
title: The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it
status: backlog
owner: alex
created: 2027-01-02T08:59:15Z
updated: 2027-01-02T11:48:22Z
transitions: []
tags: [cli, flaiover]
topics: [agents, dashboard]
touches: [flai/internal/closeout/closeout.go, flai/internal/closeout/closeout_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/hostapi/resolve_status.go, flai/internal/hostapi/resolve_status_test.go, flai/internal/checksstate/checksstate.go, flai/internal/checksstate/checksstate_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/kluster_requests_test.go, flai/internal/hostapi/writes_host.go, flai/internal/hostapi/writes_test.go, flai/cmd/checks.go, flai/cmd/checks_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/start_test.go, flai/cmd/serve_actions.go, flai/cmd/serve_actions_test.go, flai/internal/serve/assistant.go, flai/internal/serve/assistant_test.go, flai/internal/assistant/assistant.go, flai/internal/assistant/store.go, flai/internal/assistant/assistant_test.go, flai/internal/hostapi/assistant.go, flai/internal/hostapi/assistant_test.go, flaiover/src/lib/review.ts, flaiover/src/lib/review.test.ts, flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/routes/activity/+page.svelte, flaiover/src/routes/activity/activity.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, flaiover/src/lib/assistant.ts, flaiover/src/lib/components/AssistantChat.svelte, flaiover/src/lib/components/AssistantChat.svelte.test.ts, design/components/flaiover/src/lib/components/AssistantChat.examples.json, design/system/flai-cli.md, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md, design/issues/summary.md, flai/internal/kluster/request.go]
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
      seconds: 307
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 42
          output: 36690
          cache_read: 6036694
          cache_write: 411828
          cost: 5.2359
    - kind: orchestrator
      seconds: 104
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 14
          output: 125
          cache_read: 833136
          cache_write: 80254
          cost: 1.1531
cost_of_delay:
  inputs:
    time_lost_per_cycle: 8m
    by: flai
    at: 2027-01-02T08:59:15Z
  value: 20
  by: planner-S-1157
  at: 2027-01-02T11:16:32Z
forecast:
  duration: 2h30m
  delivery: 2027-01-04T10:11:00Z
  basis: "Its own forecast of 2h30m; 35th in the pull order with an in-progress limit of 2, behind S-0997, S-1148, S-1160, S-1159, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154 and S-1155."
  by: flai
  at: 2027-01-02T11:48:22Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:17:40Z
---
# S-1157 The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it

## Goal

This story remediates [I-0530](../../../design/issues/I-0530-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md), "The image refusals carry Make the image as an action, but a refused agent start, close-out, or checks run passes the action to no thread, run record, or refusal data, so the dashboard draws no button for it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0530 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0530 is closed with `flai issue close I-0530 --reason` saying what fixed it

## Tasks
- T-5010 A close-out, rebase and resolve, or state job that could not run records why and the actions its error carries, its thread carries them, and resolve.status serves them
- T-5011 A checks run whose check could not start records why and the actions its error carries, its thread and its job carry them, and checks.status serves them
- T-5012 A strategic agent's failed start and an assistant's turn that could not start record the actions their error carries, and agent.status and assistant.get serve them
- T-5013 The review page says why a close-out, a job, or a check could not run, and draws the steps that clear it as buttons
- T-5014 Each agent's page, the activity page, and the assistant's chat draw a failed start's actions under its words, the guides say where the buttons are, and I-0530 is closed

## Notes

Cost of delay inputs set by flai from I-0530. time_lost_per_cycle 8m: 10m per occurrence × 1 occurrence ÷ 1.3 cycles of 168h (first reported 2026-12-24T06:55:35Z, 9.1 days before this story).

### Planning

**What is left of the cause, read in the code.** The issue is from 2026-12-24, and part of it is fixed since.

- A story's agent: done. S-1072 records the actions of a failed start on its run, and the story's page and the board draw them. Only the activity page still shows the words alone.
- A strategic agent: the thread on agents that cannot be started carries the button, and so does the answer to whoever asked for the start. Its recorded run carries none, so the agent's own page and the orchestrator's card on the activity page show the words alone.
- The operator's assistant: nothing carries it. Its turn fails with the words in the chat, and no thread is opened for it.
- A close-out, a rebase and resolve, and a state job: nothing carries it. A close-out that could not run leaves its reason in its log and the journal alone. The review page passes over a close-out that ended.
- A checks run: nothing carries it. Its record says only that the check did not start, and the reason is in its log.

**Solution.** Each record keeps the error's words and the actions that error carries, as a story's agent's run does since S-1072. The host API serves them with the host action they need, and the dashboard draws them with `Actions.svelte` beside the words. A send-back thread over a missing image gets the button too. Nothing is special to images: any action that the error of a start, a job, or a check carries goes the same way. No ADR is needed: ADR-0402 § 2 already says a message's steps ride beside its words, and the new fields are additions an older flai ignores.

**Left as it is.** The `verified` event and `flai verify --last` name no action, since a story's agent reads them. The one-line texts, a tooltip and a card's dot, stay words alone.

**Touches.** The story declared none.

- Goal, from the files and records the issue names: `agents_start.go`, `agents.go`, `verifyjob.go`, and `checks.go` in `flai/internal/serve`, `flai/internal/closeout/closeout.go`, `flai/internal/checksstate/checksstate.go`, the issue's file, and `design/issues/summary.md`.
- Layout, Go: `resolvejob.go`, `statejob.go`, and `kluster.go` in `flai/internal/serve`, which write the threads and job records such a failure ends in; `assistant.go` there, with `flai/internal/assistant`, for the chat's message; `flai/internal/kluster/request.go`, whose job state carries the actions; `resolve_status.go`, `writes_host.go`, and `assistant.go` in `flai/internal/hostapi`, `flai/cmd/serve_actions.go`, and `flai/cmd/checks.go`, which answer with these records; and the tests beside them.
- Layout, dashboard: `Review.svelte` with `$lib/review.ts`, `AgentPage.svelte`, `ActivityView.svelte`, the activity page, the assistant's page, and `AssistantChat.svelte` with `$lib/assistant.ts` and its examples, which show these words today; and their tests.
- Design: `design/system/flai-cli.md`, `docs/users/flai.md`, and `docs/operators/index.md`, each of which says today that nothing passes the action on, `design/system/strategic-agents.md`, `design/system/flaiover-dashboard.md`, and `docs/users/flaiover.md`.
- Co-change confirms most of the tests, `review.ts`, `resolvejob.go`, `statejob.go`, `kluster.go`, `agents.go`, and the documents. Left out of what it lists: `docs/users/flai-reference.md` and `docs/operators/settings.md`, since no command, flag, or setting changes; `flai/internal/serve/restart.go`, which clears a run's actions already; `flaiover/src/lib/server/agent.ts`, which passes flai's answers whole; `flai/internal/harness` and `flai/cmd/verify.go`, which hold nothing that changes.

No folder touch.

**After.** None. S-1149 adds a step kept to a shell beside the actions on the same runs, chat message, and components. This story's agent should expect its fields there, but reads none of them. S-1122, S-1126, S-1127, and S-1128 move some of the same files to packages of their own.

**Forecast.** flai says 2h5m, at size 59. Raised to 2h30m: two stories of the same kind and size took longer than that rate, S-1043 with 2h29m over 50 touches and S-1071 with 5h46m over 64. S-1072, with one record and two components, took 1h54m. Delivery is flai's, 25 minutes later.

**Cost of delay.** flai's 20 USD a week stands: 8 minutes lost per weekly cycle at 150 USD an hour. It rests on one occurrence, which a story's agent found while it worked and no operator reported.
