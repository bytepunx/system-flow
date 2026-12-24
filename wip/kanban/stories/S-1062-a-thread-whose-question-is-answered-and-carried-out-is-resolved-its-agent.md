---
id: S-1062
type: story
nature: improvement
title: "A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review"
status: backlog
parent: E-0045
owner: alex
created: 2026-12-24T17:02:08Z
updated: 2026-12-24T17:52:37Z
transitions: []
tags: [cli, conventions]
topics: [threads, acceptance, workflow, strategic-agents]
touches: [flai/internal/threads, flai/internal/mcpserver, flai/internal/workitem/rules.go, design/conventions/work-management.md, template/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/design/conventions/strategic-agents.md, design/system/flai-cli.md, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/inbox_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, flai/internal/workitem/transition.go, flai/internal/workitem/rules_test.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, docs/users/flai.md]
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
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 54
          cache_read: 277355
          cache_write: 27716
          cost: 0.116
draft: true
forecast:
  duration: 1h15m
  delivery: 2026-12-25T16:18:00Z
  basis: "Its own forecast of 1h15m; 36th in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241, S-1036, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1056, S-1057, S-1060 and S-1061."
  by: flai
  at: 2026-12-24T17:52:37Z
---
# S-1062 A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review

## Goal

No thread stays open once its question has an answer and that answer has been carried out. The agent that opened it resolves it. flai reminds it to, and resolves the thread itself at the move to review when the agent did not, so the operator never resolves an answered thread by hand to unblock an acceptance.

## Acceptance criteria

- [ ] `design/conventions/work-management.md` and `strategic-agents.md`, and their template copies, tell an agent to resolve each thread it opened with `thread_resolve` and a reason naming the answer and what it did, once the answer is carried out, and before its next `task_done` or the story's move to review.
- [ ] `task_done`, `flai task done`, and `inbox` list each thread the story's agent opened on its story or one of its tasks that is answered and not resolved: its last entry is someone else's answer, or the operator's confirmation of a recommendation, and the agent has written nothing since. Each is listed with a line saying to resolve it once the answer is carried out.
- [ ] The story's move to `review` resolves each such thread, with a reason naming the answer's entry and the move. It leaves alone a thread on which the agent asked something after the answer, and a thread that awaits the operator or another agent.
- [ ] The orchestrator, once a reply on a thread it opened leaves nothing for it to do, resolves the thread with a reason (the wake on that reply is S-1063's).
- [ ] Tests cover the success path and its failure paths, with a fixture that replays TH-1620 (an agent's question, the orchestrator's recommendation, the operator's confirmation, the agent's work, the move to review), after which the thread is resolved. A thread whose last entry asks a further question stays open. So does a thread a planner opened on the story. A thread with a pending recommendation stays open too. A resolve that fails leaves the move refused with the thread named, never half done.
- [ ] `design/system/flai-cli.md` describes the list in `task_done` and `inbox`, and the resolve at the move to review.

## Tasks
- T-4516 The threads package lists the threads an agent opened on a story that are answered and not resolved, and resolves them
- T-4517 The work-management and strategic-agents conventions tell an agent to resolve each thread it opened once its answer is carried out
- T-4518 task_done, flai task done, and inbox list each answered thread the story's agent opened, with a line saying to resolve it
- T-4519 The move to review resolves each answered thread the story's agent opened, or is refused naming the thread when a resolve fails
- T-4520 The CLI design and the user guide describe the answered-thread list and the resolve at the move to review

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 2): close answered threads that wait for no response, by nudging the story's agent or by resolving them once the answer is carried out. The criteria do both: the nudge in `task_done` and `inbox`, and the resolve at the move to review as the backstop.

The case that prompted it: S-1058's agent was started again by the operator's confirmation on TH-1620 at 2026-12-24T16:22:45Z, carried out the answer, and moved S-1058 to review at 16:25:45Z without resolving the thread. The operator resolved it at 16:26:54Z before accepting. D-0756 records that an open thread holds an acceptance whatever it asks.

### Planning

Planned by planner-E-0045 on 2026-12-24, from the code as an explorer read it.

What the code does today:

- A story's agent may already call `thread_resolve` (`flai/internal/guard/call.go`). Sub-agents may not. No code resolves a question thread when its agent acts, and the move to review resolves nothing.
- The move runs through `workitem.Repo.TransitionChecked` (`flai/internal/workitem/transition.go`) with `MoveChecks` built in two places: `flai/cmd/move.go` and the MCP `item_move` handler in `flai/internal/mcpserver/server.go`. `workitem` cannot import `threads`, so the resolve reaches the move as a callback in `MoveChecks` and `MoveOptions` (`rules.go`), as `Kluster` and `Rebase` do.
- `task_done`'s answer carries an inbox (ADR-0179), built by `flai/internal/inbox/inbox.go` and passed on by `flai/internal/mcpserver/task.go` and `flai/internal/taskdone/taskdone.go`.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/conventions/strategic-agents.md`, `design/system/flai-cli.md` | Declared. |
| `flai/internal/threads`, `flai/internal/mcpserver` | Declared, folders. Kept because the story declared them. The tasks name their files, which replace them in the story's claim (ADR-0096). |
| `template/design/conventions/work-management.md`, `template/design/conventions/strategic-agents.md` | Declared. No such paths exist: the template's copies are under `template/root/design/conventions/`, added below. Kept since the story declared them. The plan thread proposes dropping them. |
| `flai/internal/threads/answered.go`, `answered_test.go` | Layout, new. The answered-and-unresolved selection and its resolve, with the TH-1620 fixture. |
| `flai/internal/inbox/inbox.go`, `inbox_test.go`, `flai/internal/mcpserver/task.go`, `task_test.go`, `inbox_test.go`, `flai/internal/taskdone/taskdone.go`, `taskdone_test.go`, `flai/cmd/task_done.go`, `task_done_test.go` | Layout. Criterion 2: the inbox builder and each place that prints it. |
| `flai/internal/workitem/transition.go`, `rules_test.go`, `flai/cmd/move.go`, `move_test.go`, `flai/internal/mcpserver/server.go`, `items_write_test.go` | Layout. Criterion 3: the move's callback and its two callers. |
| `template/root/design/conventions/work-management.md`, `template/root/design/conventions/strategic-agents.md`, `template/CHANGELOG.md` | Co-change. Each convention change lands in the template in the same story, with a changelog line. |
| `docs/users/flai.md` | Co-change, 54% of these touches' commits. It describes `flai task done`'s output and `flai move`. |

No folder touch beyond the declared ones. Write each convention change as a bullet of its own: S-1061, S-1064, S-1065, and S-1067 also change `work-management.md` or `strategic-agents.md`.

`after`: none. S-1067 builds on this story's resolve at the move, to resolve flai's own send-back thread there before its new rule checks.

Figures:

- Forecast 1h15m, raised from `flai forecast`'s 28m at size 14 (6 criteria, 8 touches). The plan names 29 touches. The resolve has to be all or nothing with the move, and the TH-1620 fixture replays five entries.
- Cost of delay: none yet. Neither this story nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, on the epic.
