---
id: S-1063
type: story
nature: improvement
title: "Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it"
status: done
parent: E-0045
owner: alex
created: 2026-12-24T17:02:21Z
updated: 2026-12-29T13:04:03Z
transitions:
  - to: ready
    at: 2026-12-29T08:09:10Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T09:23:49Z
    by: agent-S-1063
  - to: review
    at: 2026-12-29T12:59:49Z
    by: agent-S-1063
  - to: validate
    at: 2026-12-29T13:03:14Z
    by: flai
  - to: done
    at: 2026-12-29T13:04:03Z
    by: orchestrator
tags: [cli, conventions, template]
topics: [threads, workflow, strategic-agents, orchestration]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_activity.go, flai/internal/serve/orchestrate.go, flai/internal/serve/role_events.go, flai/internal/threads, design/system/flai-cli.md, design/system/strategic-agents.md, flai/internal/threads/owner.go, flai/internal/threads/owner_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/role_events_test.go, flai/internal/inbox/threadevents.go, flai/internal/inbox/threadevents_test.go, design/issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md, design/issues/summary.md, flai/internal/serve/replan.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, design/adrs/README.md, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, design/workflows/roles/README.md, template/root/design/workflows/roles/README.md, flai/internal/roles/start.go, template/CHANGELOG.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, design/system/workflow.md, design/system/agent-narrative.md, docs/users/flai.md, design/adrs/0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md, flai/internal/serve/agents_launch.go, flai/internal/roles/start_test.go, flai/internal/serve/replan_test.go, flai/internal/serve/role.go]
after: [S-1061]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 12974
  priced_by: harness
  turns:
    - day: 2026-12-29
      ceremony: 3
      work: 100
  subagents:
    - type: claude
      runs: 5
      calls: 193
      cost: 16.1915
      last: 2026-12-29T12:35:52Z
    - type: general-purpose
      runs: 7
      calls: 236
      cost: 19.283
      last: 2026-12-29T09:58:17Z
    - type: verifier
      runs: 2
      calls: 25
      cost: 1.6883
      last: 2026-12-29T12:33:17Z
  models:
    - model: claude-opus-5-5
      input: 2867
      output: 455569
      cache_read: 69241950
      cache_write: 4878768
      cost: 49.0412
    - model: claude-sonnet-5-6
      input: 54
      output: 39300
      cache_read: 3032506
      cache_write: 396774
      cost: 1.6883
  strategic:
    - kind: planner
      seconds: 276
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 30
          output: 29260
          cache_read: 2540241
          cache_write: 265377
          cost: 3.2164
    - kind: orchestrator
      seconds: 387
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 91
          cache_read: 351929
          cache_write: 28073
          cost: 0.1445
        - model: claude-opus-5-6
          input: 51
          output: 295
          cache_read: 2046757
          cache_write: 418796
          cost: 2.7543
        - model: claude-sonnet-5-6
          input: 36
          output: 185
          cache_read: 1361042
          cache_write: 261388
          cost: 0.8554
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: orchestrator
    at: 2026-12-28T19:45:33Z
  value: 75
  by: planner-S-1063
  at: 2026-12-28T19:47:30Z
forecast:
  duration: 1h34m
  delivery: 2026-12-29T11:13:00Z
  basis: "Its own forecast of 1h34m; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1065, S-1070, S-1072 and S-1074."
  by: flai
  at: 2026-12-29T09:03:06Z
finalized:
  by: orchestrator
  at: 2026-12-28T19:51:44Z
evidence:
  - criterion: "A reply on an open thread by anyone but its owner starts the owner when it is not running. The story's agent is started in its last run's session, told the thread, while its story is in progress (a story in review or validate goes back first, as S-1061 does). The orchestrator is started with the reason `thread:TH-nnnn` for a thread it opened. A planner is started on its item, as an orchestrator's planner run for a thread does (S-0524), for a thread a planner opened. A project role is started by its trigger for a thread its run opened."
    commit: 2a474d48fe6f0f66a2615bd741d8611ac741da81
    files: [flai/internal/threads/owner.go, flai/internal/serve/agents_restart.go, flai/internal/harness/harness.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/replan.go, flai/internal/serve/plan.go, flai/internal/serve/role_events.go, flai/internal/serve/role.go]
    test: "TestAReplyOnAThreadOnAStoryInProgressStartsItsAgentInItsSession, TestAReplyToTheOrchestratorsThreadStartsItOnceForTheThread, TestAReplyOnAPlannersThreadStartsThePlannerOnItsItem, TestARoleIsStartedForAReplyToAThreadItsRunOwnsAlone; flai verify S-1063 passed at 2a474d4"
    by: agent-S-1063
    at: 2026-12-29T12:59:43Z
  - criterion: "A running owner learns of the reply from `wait_for_events` and `inbox` as a change of kind `thread`, with a test that holds for each kind of owner."
    commit: 2a474d48fe6f0f66a2615bd741d8611ac741da81
    files: [flai/internal/inbox/inbox.go, flai/internal/inbox/threadevents.go, flai/internal/inbox/threadevents_test.go]
    test: "TestAReplyReachesTheThreadsOwnerOfEachKind (all four owner kinds), TestAnOpenerThatOwnsTheThreadTakesPartInIt; flai verify S-1063 passed at 2a474d4"
    by: agent-S-1063
    at: 2026-12-29T12:59:43Z
  - criterion: The owner is not started for its own entry, for a recommendation awaiting the operator's confirmation (that awaits the operator, not the owner), for a resolve, or for a thread on a story that is done, cancelled, or archived. It is started once per reply, spends no automatic restart, and is not started while its host action or the project's agent block turns it off, which is logged with the reason.
    commit: 2a474d48fe6f0f66a2615bd741d8611ac741da81
    files: [flai/internal/threads/owner.go, flai/internal/threads/owner_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/orchestrate.go, flai/internal/serve/replan.go, flai/internal/serve/role_events.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_activity.go]
    test: "TestWhatStartsNoAgentOnAThreadOnItsStory, TestAFinishedStorysThreadHasNoOwner, TestAReplyOnAFinishedStorysThreadGivesTheOrchestratorNoReason, TestAReplyOnAFinishedStorysThreadDoesNotStartTheOrchestrator, planner_triggers_test and role_events_test off/own-entry cases, TestAStorysAgentThatEndsOnARecommendationOnItsPlannersThreadWaitsForTheConfirmation; flai verify S-1063 passed at 2a474d4"
    by: agent-S-1063
    at: 2026-12-29T12:59:43Z
  - criterion: "Tests cover the success path for each owner and its failure paths: an owner whose last run has no session gets a new one told the thread; an owner that cannot be started (its harness missing, a usage limit) leaves the thread awaiting it and logs why; two replies before the owner runs start it once; a reply by the owner itself starts nothing."
    commit: 2a474d48fe6f0f66a2615bd741d8611ac741da81
    files: [flai/internal/serve/agents_restart_test.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/role_events_test.go, flai/internal/harness/harness_test.go, flai/internal/roles/start_test.go]
    test: "Per owner: new session told the thread, harness named nowhere, usage limit held, two replies one start, own entry starts nothing (e.g. TestAReplyToAnAgentWhoseHarnessIsMissingStartsNothingAndLogsIt, TestAReplyToAnOrchestratorWhoseHarnessIsMissingStaysQueuedAndLogsIt, TestAReplyToAPlannerWaitsForAHeldProviderAndStartsOnceItClears, TestAReplyToARoleWhoseHarnessIsMissingStaysQueuedAndLogsIt, TestARoleStartedForAReplyIsToldTheThread); flai verify S-1063 passed at 2a474d4"
    by: agent-S-1063
    at: 2026-12-29T12:59:43Z
  - criterion: "`design/system/flai-cli.md` and `design/system/strategic-agents.md` say who owns a thread and that any reply wakes it. I-0515 is closed if this story settles it, or bumped naming what is left."
    commit: 2a474d48fe6f0f66a2615bd741d8611ac741da81
    files: [design/system/flai-cli.md, design/system/strategic-agents.md, design/issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md, design/issues/summary.md]
    test: "flai-cli.md § Who owns a thread, strategic-agents.md § A reply to its thread and A reply to its own thread; I-0515 closed; markdown tier and flai check passed in flai verify S-1063 at 2a474d4"
    by: agent-S-1063
    at: 2026-12-29T12:59:43Z
---
# S-1063 Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it

## Goal

A reply on a thread always reaches the agent that owns the thread, whether or not that agent ended asking a question. The owner is the story's agent for a thread on its story or one of its tasks, and otherwise the opener: the orchestrator, the planner of the item, or the project role whose run opened it. Today flai serve's `resume` starts a story's agent again only when it ended waiting on its own question (`asked`, `answered` in `flai/internal/serve/agents_activity.go`). An agent that ended after moving its story on never hears a reply on its story.

## Acceptance criteria

- [x] A reply on an open thread by anyone but its owner starts the owner when it is not running. The story's agent is started in its last run's session, told the thread, while its story is in progress (a story in review or validate goes back first, as S-1061 does). The orchestrator is started with the reason `thread:TH-nnnn` for a thread it opened. A planner is started on its item, as an orchestrator's planner run for a thread does (S-0524), for a thread a planner opened. A project role is started by its trigger for a thread its run opened.
- [x] A running owner learns of the reply from `wait_for_events` and `inbox` as a change of kind `thread`, with a test that holds for each kind of owner.
- [x] The owner is not started for its own entry, for a recommendation awaiting the operator's confirmation (that awaits the operator, not the owner), for a resolve, or for a thread on a story that is done, cancelled, or archived. It is started once per reply, spends no automatic restart, and is not started while its host action or the project's agent block turns it off, which is logged with the reason.
- [x] Tests cover the success path for each owner and its failure paths: an owner whose last run has no session gets a new one told the thread; an owner that cannot be started (its harness missing, a usage limit) leaves the thread awaiting it and logs why; two replies before the owner runs start it once; a reply by the owner itself starts nothing.
- [x] `design/system/flai-cli.md` and `design/system/strategic-agents.md` say who owns a thread and that any reply wakes it. I-0515 is closed if this story settles it, or bumped naming what is left.

## Tasks
- T-4521 The threads package names a thread's owner and finds a reply to that owner
- T-4522 flai serve starts a story's agent on any reply on a thread on its story in progress, not only on its own question
- T-4523 flai serve starts the planner on its item when a thread a planner opened is replied to
- T-4524 The orchestrator is started with the reason thread:TH-nnnn, and a project role by its trigger, on a reply to a thread it opened
- T-4525 A running owner of each kind gets a reply on its thread as a change of kind thread
- T-4526 The CLI and strategic-agents designs say who owns a thread and that any reply wakes it, and I-0515 is closed or bumped
- T-4556 An ADR records who owns a thread, what counts as a reply to its owner, and that a reply starts a planner without the orchestrator
- T-4557 The planner's start prompt names the thread a reply came on, whoever replied and whoever asked for the run
- T-4558 A story's agent that ends while a recommendation on another's thread on its story awaits the operator is judged asked, not failed
- T-4559 The convention, the workflow and narrative designs, and the user guide no longer say that only an answered question or the orchestrator wakes a thread's owner
- T-4619 An orchestrator, planner, or role that cannot be started for a reply keeps the reply awaiting it, and a role started for one is told the thread
- T-4620 The orchestrator is not started for a reply on a thread it opened on a story that is done, cancelled, or archived

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 3). See E-0045's Notes.

Related: I-0515 (flai serve restarts a story's agent that ended waiting on a thread its planner opened, since only the agent's own question counts as asked). S-1061 is the review case, which also sends the story back. S-1062 has the woken owner resolve a thread whose answer it has carried out.

### Planning

Planned by planner-E-0045 on 2026-12-24. Revisited by planner-S-1063 on 2026-12-28 against the code on main.

What the code does today:

- Story agents. `resume` (`flai/internal/serve/agents_restart.go`) starts a run only when it ended `asked` and `answered` (`agents_activity.go`) finds the answer. Nothing else wakes a story's agent but the send-back starters.
- Orchestrator. It wakes on `awaits-orchestrator` (`orchestrate_reasons.go`, ADR-0350), and on a thread it takes part in through the inbox's `Summarize` rule, since the opener is always a participant. `orchestrateReason.prime` already gives the form `thread:TH-nnnn`. So T-4524 is mostly tests for it.
- Project roles. `awaitingRole` (`role_events.go`) turns an answer on a thread the role's agent takes part in into a reason. This story tests it.
- Planner. `judgePlan` (`plan.go`) records `asked` at the run's end, and only the orchestrator starts the planner again for a thread, and only for an entry of the operator's (`plancandidates.go`, ADR-0222). The planner's start on its own thread is the new code here.
- `Summarize` (`flai/internal/inbox/inbox.go`) keeps a pending recommendation from awaiting the opener alone. On a thread its planner opened, it still awaits the story's agent, against criterion 3 (I-0515).

For the story's agent, where the tasks leave room:

- T-4523: flai serve's own planner starts are the replanner's (`flai/internal/serve/replan.go`): its queue, one planner at a time, the budget hold, and `worked`, which keeps the planner off a story its agent works. Queue the reply's start there, as `queueBacklog` does, rather than beside it. Read the replies from the thread files at each look, so that none is lost while flai serve is down.
- A run that started before the reply and has ended is started again once. The new run starts after the reply, so nothing more needs to be kept (`startedBefore`).
- T-4522: `Answered` in `flai/internal/harness/harness.go` tells the agent that "the designer has answered your question". That is wrong for a reply on a thread it did not open, so the prompt needs words of its own. S-1061 adds words for a thread send-back beside it.
- T-4522 leaves alone a run the operator stopped, and a story with a block that the operator or an agent wrote, as `resume` does now.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/agents_restart.go`, `agents_activity.go`, `orchestrate.go`, `role_events.go`, `design/system/flai-cli.md`, `design/system/strategic-agents.md` | Declared. |
| `flai/internal/threads` | Declared, a folder. Kept because the story declared it. Its tasks name `owner.go` and `owner_test.go`, which replace it in the story's claim (ADR-0096). |
| `flai/internal/threads/owner.go`, `owner_test.go` | Layout, new. Who owns a thread, and whether its newest entry is a reply to that owner. |
| `flai/internal/serve/agents_restart_test.go` | Layout. The story agent's start. |
| `flai/internal/serve/agents_start.go`, `flai/internal/harness/harness.go`, `harness_test.go` | Layout, added on 2026-12-28. What the journal, the event, and the agent are told of the reply. |
| `flai/internal/serve/agents_test.go` | Layout, added on 2026-12-28. How a run's end is judged is tested here (T-4558). |
| `flai/internal/serve/plan.go`, `plan_test.go`, `planner_triggers_test.go` | Layout. The planner's start on a reply to its thread. |
| `flai/internal/serve/replan.go` | Layout, added on 2026-12-28. The queue flai serve starts planners from. |
| `flai/internal/serve/orchestrate_reasons.go`, `orchestrate_reasons_test.go`, `orchestrate_test.go`, `role_events_test.go` | Layout. The orchestrator's reason and the role's trigger, with their tests. |
| `flai/internal/inbox/threadevents.go`, `threadevents_test.go` | Layout. Criterion 2: the `thread` change a running owner gets. |
| `flai/internal/inbox/inbox.go`, `inbox_test.go` | Layout, added on 2026-12-28. `Summarize`, which decides whom a thread awaits, and so what `inbox` and the change say. |
| `design/workflows/roles/planner.md`, `README.md`, their copies under `template/root/`, `flai/internal/roles/baseline/planner.md`, `flai/internal/roles/start.go` | Layout, added on 2026-12-28. The planner's start prompt (T-4557). |
| `design/conventions/strategic-agents.md`, its copy under `template/root/`, `template/CHANGELOG.md` | Design and co-change, added on 2026-12-28. The convention has the orchestrator start the planner again (T-4559). |
| `design/system/workflow.md`, `design/system/agent-narrative.md`, `docs/users/flai.md` | Co-change, added on 2026-12-28. Each states a rule this story replaces (T-4559). |
| `design/adrs/README.md` | Co-change, added on 2026-12-28. T-4556's ADR; its own file has no name yet. |
| The I-0515 file, `design/issues/summary.md` | Criterion 5. |

Not taken: the other paths `flai touches suggest` lists, such as `docs/operators/index.md`, `docs/operators/settings.md`, and `docs/users/flai-reference.md`. The story adds no command and no setting.

No folder touch beyond the declared one. S-1061, S-1062, S-1065, and S-1067 change some of the same documents, so write each change as a bullet or sentence of its own.

`after`:

- S-1061: this story reads S-1061's send-back for a story in review or validate, which criterion 1 names, and the helper S-1061 adds to `flai/internal/threads/threads.go` that tells a reply from a resolve.

Figures:

- Forecast 1h34m, as `flai forecast` gives it at size 46 (5 criteria, 41 touches). It stands unadjusted. It was 1h15m at 21 touches; the four new tasks and the touches the old ones lacked make up the difference. Delivery is flai's date for it.
- Cost of delay: 75 USD a week, as `flai cod` works it out from the 30m of time lost per cycle set on TH-1661, at `planning.hour_rate` 150. It stands unadjusted. With an input of its own, the story takes no share of the value of E-0045, whose input still waits on TH-1627.
- 2026-12-29T13:03:14Z: moved to validate: approved by orchestrator at 2026-12-29T13:02:37Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 2a474d48fe6f0f66a2615bd741d8611ac741da81
- Lane: S-1063-20261229T130316Z
- Enqueued verified: 2a474d48fe6f0f66a2615bd741d8611ac741da81
- At: 2026-12-29T13:04:03Z

Verdict: accept. All five criteria are met at 2a474d48fe6f0f66a2615bd741d8611ac741da81.

- 1: flai/internal/threads/owner.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_start.go, flai/internal/harness/harness.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/plan.go, flai/internal/serve/replan.go, flai/internal/serve/role_events.go, flai/internal/serve/role.go
- 2: flai/internal/inbox/inbox.go, flai/internal/inbox/threadevents.go, flai/internal/inbox/threadevents_test.go
- 3: flai/internal/threads/owner.go, flai/internal/threads/owner_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_launch.go, flai/internal/serve/orchestrate.go, flai/internal/serve/replan.go, flai/internal/serve/role_events.go
- 4: flai/internal/serve/agents_restart_test.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/role_events_test.go, flai/internal/harness/harness_test.go, flai/internal/threads/owner_test.go
- 5: design/system/flai-cli.md, design/system/strategic-agents.md, design/issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md, design/issues/summary.md
