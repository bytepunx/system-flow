---
id: S-1063
type: story
nature: improvement
title: "Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it"
status: backlog
parent: E-0045
owner: alex
created: 2026-12-24T17:02:21Z
updated: 2026-12-24T17:52:37Z
transitions: []
tags: [cli]
topics: [threads, workflow, strategic-agents, orchestration]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_activity.go, flai/internal/serve/orchestrate.go, flai/internal/serve/role_events.go, flai/internal/threads, design/system/flai-cli.md, design/system/strategic-agents.md, flai/internal/threads/owner.go, flai/internal/threads/owner_test.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/planner_triggers_test.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/role_events_test.go, flai/internal/inbox/threadevents.go, flai/internal/inbox/threadevents_test.go, design/issues/I-0515-flai-serve-restarts-a-story-s-agent-that-ended-waiting-on-a-thread-its-planner.md, design/issues/summary.md]
after: [S-1061]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 24
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 10
          output: 91
          cache_read: 351929
          cache_write: 28073
          cost: 0.1445
draft: true
forecast:
  duration: 1h15m
  delivery: 2026-12-25T17:18:00Z
  basis: "Its own forecast of 1h15m; 37th in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241, S-1036, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1056, S-1057, S-1060, S-1061 and S-1062."
  by: flai
  at: 2026-12-24T17:52:37Z
---
# S-1063 Any reply on a thread wakes the agent that owns it: the story's agent whatever state its story is in, and the orchestrator, planner, or role that opened it

## Goal

A reply on a thread always reaches the agent that owns the thread, whether or not that agent ended asking a question. The owner is the story's agent for a thread on its story or one of its tasks, and otherwise the opener: the orchestrator, the planner of the item, or the project role whose run opened it. Today flai serve's `resume` starts a story's agent again only when it ended waiting on its own question (`asked`, `answered` in `flai/internal/serve/agents_activity.go`). An agent that ended after moving its story on never hears a reply on its story.

## Acceptance criteria

- [ ] A reply on an open thread by anyone but its owner starts the owner when it is not running. The story's agent is started in its last run's session, told the thread, while its story is in progress (a story in review or validate goes back first, as S-1061 does). The orchestrator is started with the reason `thread:TH-nnnn` for a thread it opened. A planner is started on its item, as an orchestrator's planner run for a thread does (S-0524), for a thread a planner opened. A project role is started by its trigger for a thread its run opened.
- [ ] A running owner learns of the reply from `wait_for_events` and `inbox` as a change of kind `thread`, with a test that holds for each kind of owner.
- [ ] The owner is not started for its own entry, for a recommendation awaiting the operator's confirmation (that awaits the operator, not the owner), for a resolve, or for a thread on a story that is done, cancelled, or archived. It is started once per reply, spends no automatic restart, and is not started while its host action or the project's agent block turns it off, which is logged with the reason.
- [ ] Tests cover the success path for each owner and its failure paths: an owner whose last run has no session gets a new one told the thread; an owner that cannot be started (its harness missing, a usage limit) leaves the thread awaiting it and logs why; two replies before the owner runs start it once; a reply by the owner itself starts nothing.
- [ ] `design/system/flai-cli.md` and `design/system/strategic-agents.md` say who owns a thread and that any reply wakes it. I-0515 is closed if this story settles it, or bumped naming what is left.

## Tasks
- T-4521 The threads package names a thread's owner and finds a reply to that owner
- T-4522 flai serve starts a story's agent on any reply on a thread on its story in progress, not only on its own question
- T-4523 flai serve starts the planner on its item when a thread a planner opened is replied to
- T-4524 The orchestrator is started with the reason thread:TH-nnnn, and a project role by its trigger, on a reply to a thread it opened
- T-4525 A running owner of each kind gets a reply on its thread as a change of kind thread
- T-4526 The CLI and strategic-agents designs say who owns a thread and that any reply wakes it, and I-0515 is closed or bumped

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 3). See E-0045's Notes.

Related: I-0515 (flai serve restarts a story's agent that ended waiting on a thread its planner opened, since only the agent's own question counts as asked). S-1061 is the review case, which also sends the story back. S-1062 has the woken owner resolve a thread whose answer it has carried out.

### Planning

Planned by planner-E-0045 on 2026-12-24, from the code as an explorer read it.

What the code does today:

- Story agents. `resume` (`flai/internal/serve/agents_restart.go`) starts a run only when it ended `asked` and `answered` (`agents_activity.go`) finds the answer. Nothing else wakes a story's agent but the send-back starters.
- Orchestrator. It wakes on `awaits-orchestrator` (`orchestrate_reasons.go`, ADR-0350), and on a thread it takes part in through the inbox's `Summarize` rule, since the opener is always a participant. So the orchestrator's case is mostly built. This story tests it and gives it the reason `thread:TH-nnnn`.
- Project roles. `awaitingRole` (`role_events.go`) turns an answer on a thread the role's agent takes part in into a reason. This story tests it.
- Planner. `judgePlan` (`plan.go`) records `asked` at the run's end, and only the orchestrator starts the planner again (`plancandidates.go`, ADR-0222). The planner's start on its own thread is the new code here.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/serve/agents_restart.go`, `agents_activity.go`, `orchestrate.go`, `role_events.go`, `design/system/flai-cli.md`, `design/system/strategic-agents.md` | Declared. |
| `flai/internal/threads` | Declared, a folder. Kept because the story declared it. Its tasks name `owner.go` and `owner_test.go`, which replace it in the story's claim (ADR-0096). |
| `flai/internal/threads/owner.go`, `owner_test.go` | Layout, new. Who owns a thread, and whether its newest entry is a reply to that owner. |
| `flai/internal/serve/agents_restart_test.go` | Layout. The story agent's start. |
| `flai/internal/serve/plan.go`, `plan_test.go`, `planner_triggers_test.go` | Layout. The planner's start on a reply to its thread. |
| `flai/internal/serve/orchestrate_reasons.go`, `orchestrate_reasons_test.go`, `orchestrate_test.go`, `role_events_test.go` | Layout. The orchestrator's reason and the role's trigger, with their tests. |
| `flai/internal/inbox/threadevents.go`, `threadevents_test.go` | Layout. Criterion 2: the `thread` change a running owner gets. |
| The I-0515 file, `design/issues/summary.md` | Criterion 5. |

No folder touch beyond the declared one. `design/system/strategic-agents.md` is also changed by no other story of the epic. `flai-cli.md` is a shared path.

`after`:

- S-1061: this story reads S-1061's send-back for a story in review or validate, which criterion 1 names, and the helper S-1061 adds to `flai/internal/threads/threads.go` that tells a reply from a resolve.

Figures:

- Forecast 1h15m, raised from `flai forecast`'s 26m at size 12 (5 criteria, 7 touches). The plan names 21 touches. Four kinds of owner, each with its tests. The planner's start is new code, and the rest is mostly tests of what exists.
- Cost of delay: none yet. Neither this story nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, on the epic.
