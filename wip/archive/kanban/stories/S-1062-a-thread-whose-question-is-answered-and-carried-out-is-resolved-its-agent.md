---
id: S-1062
type: story
nature: improvement
title: "A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review"
status: done
parent: E-0045
owner: alex
created: 2026-12-24T17:02:08Z
updated: 2026-12-28T22:22:10Z
transitions:
  - to: ready
    at: 2026-12-28T19:48:23Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-28T19:48:31Z
    by: agent-S-1062
  - to: review
    at: 2026-12-28T22:18:20Z
    by: agent-S-1062
  - to: validate
    at: 2026-12-28T22:21:17Z
    by: flai
  - to: done
    at: 2026-12-28T22:22:10Z
    by: orchestrator
tags: [cli, conventions]
topics: [threads, acceptance, workflow, strategic-agents]
touches: [flai/internal/threads, flai/internal/mcpserver, flai/internal/workitem/rules.go, design/conventions/work-management.md, design/conventions/strategic-agents.md, design/system/flai-cli.md, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/task.go, flai/internal/mcpserver/task_test.go, flai/internal/mcpserver/inbox_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, flai/internal/workitem/transition.go, flai/internal/workitem/rules_test.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, docs/users/flai.md, design/adrs/README.md, docs/users/flai-reference.md, design/system/workflow.md, design/system/agent-narrative.md, design/adrs/0403-a-story-s-move-to-review-resolves-each-answered-thread-its-agent-opened-on-it.md, design/issues/I-0560-flai-test-on-a-story-s-paths-passes-a-git-backed-test-that-only-the-close-out-s.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 9000
  priced_by: harness
  turns:
    - day: 2026-12-28
      ceremony: 8
      work: 95
  subagents:
    - type: general-purpose
      runs: 8
      calls: 205
      cost: 11.0484
      last: 2026-12-28T21:49:54Z
  models:
    - model: claude-opus-5-5
      input: 2403
      output: 190149
      cache_read: 35619299
      cache_write: 2066032
      cost: 22.8333
  strategic:
    - kind: planner
      seconds: 231
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 36
          output: 25480
          cache_read: 4795069
          cache_write: 358723
          cost: 4.3385
    - kind: orchestrator
      seconds: 325
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 54
          cache_read: 277355
          cache_write: 27716
          cost: 0.116
        - model: claude-opus-5-6
          input: 30
          output: 224
          cache_read: 1428233
          cache_write: 247743
          cost: 1.7728
        - model: claude-sonnet-5-6
          input: 22
          output: 129
          cache_read: 841530
          cache_write: 143368
          cost: 0.5053
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: orchestrator
    at: 2026-12-28T19:42:20Z
  value: 75
  by: planner-S-1062
  at: 2026-12-28T19:42:57Z
forecast:
  duration: 1h15m
  delivery: 2026-12-29T11:18:00Z
  basis: "flai forecast's figure at size 37 (6 criteria, 31 touches), unadjusted: a selection and an all-or-nothing resolve in threads, a list in three answers, a callback in the move, an ADR, and conventions with their template copies."
  by: planner-S-1062
  at: 2026-12-28T19:42:24Z
finalized:
  by: orchestrator
  at: 2026-12-28T19:47:31Z
---
# S-1062 A thread whose question is answered and carried out is resolved: its agent resolves it, flai nudges it to, and flai resolves it at the move to review

## Goal

No thread stays open once its question has an answer and that answer has been carried out. The agent that opened it resolves it. flai reminds it to, and resolves the thread itself at the move to review when the agent did not, so the operator never resolves an answered thread by hand to unblock an acceptance.

## Acceptance criteria

- [x] `design/conventions/work-management.md` and `strategic-agents.md`, and their template copies, tell an agent to resolve each thread it opened with `thread_resolve` and a reason naming the answer and what it did, once the answer is carried out, and before its next `task_done` or the story's move to review.
- [x] `task_done`, `flai task done`, and `inbox` list each thread the story's agent opened on its story or one of its tasks that is answered and not resolved: its last entry is someone else's answer, or the operator's confirmation of a recommendation, and the agent has written nothing since. Each is listed with a line saying to resolve it once the answer is carried out.
- [x] The story's move to `review` resolves each such thread, with a reason naming the answer's entry and the move. It leaves alone a thread on which the agent asked something after the answer, and a thread that awaits the operator or another agent.
- [x] The orchestrator, once a reply on a thread it opened leaves nothing for it to do, resolves the thread with a reason (the wake on that reply is S-1063's).
- [x] Tests cover the success path and its failure paths, with a fixture that replays TH-1620 (an agent's question, the orchestrator's recommendation, the operator's confirmation, the agent's work, the move to review), after which the thread is resolved. A thread whose last entry asks a further question stays open. So does a thread a planner opened on the story. A thread with a pending recommendation stays open too. A resolve that fails leaves the move refused with the thread named, never half done.
- [x] `design/system/flai-cli.md` describes the list in `task_done` and `inbox`, and the resolve at the move to review.

## Tasks
- T-4516 The threads package lists the threads an agent opened on a story that are answered and not resolved, and resolves them
- T-4517 The work-management and strategic-agents conventions tell an agent to resolve each thread it opened once its answer is carried out
- T-4518 task_done, flai task done, and inbox list each answered thread the story's agent opened, with a line saying to resolve it
- T-4519 The move to review resolves each answered thread the story's agent opened, or is refused naming the thread when a resolve fails
- T-4520 The CLI design and the user guide describe the answered-thread list and the resolve at the move to review
- T-4554 An ADR records that the move to review resolves the answered threads the story's agent opened, all or none with the move
- T-4555 The help of flai task done and flai move, the generated reference, and the workflow and narrative designs say what happens to an answered thread
- T-4576 Each answered thread in the inbox carries its ID, its item, and one line, so that task_done's answer stays within ADR-0179's limit

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 2): close answered threads that wait for no response, by nudging the story's agent or by resolving them once the answer is carried out. The criteria do both: the nudge in `task_done` and `inbox`, and the resolve at the move to review as the backstop.

The case that prompted it: S-1058's agent was started again by the operator's confirmation on TH-1620 at 2026-12-24T16:22:45Z, carried out the answer, and moved S-1058 to review at 16:25:45Z without resolving the thread. The operator resolved it at 16:26:54Z before accepting. D-0756 records that an open thread holds an acceptance whatever it asks.

### Planning

Planned by planner-E-0045 on 2026-12-24. Revisited by planner-S-1062 on 2026-12-28 against the code on main.

What the code does today:

- A story's agent may already call `thread_resolve` (`flai/internal/guard/call.go`), and so may the orchestrator on a thread it opened. Sub-agents may not, nor may the planner, whose role file lists no resolve. No code resolves a question thread when its agent acts, and the move to review resolves nothing.
- The move runs through `workitem.Repo.TransitionChecked` (`flai/internal/workitem/transition.go`) with `MoveChecks` built in two places: `flai/cmd/move.go` and the MCP `item_move` handler in `flai/internal/mcpserver/server.go`. `workitem` cannot import `threads`, so the resolve reaches the move as a callback in `MoveChecks` and `MoveOptions` (`rules.go`), as `Kluster` and `Rebase` do. flai serve's own moves go through `Transition`, which passes no checks, so they resolve nothing.
- `task_done`'s answer carries an inbox (ADR-0179), built by `flai/internal/inbox/inbox.go` and passed on by `flai/internal/mcpserver/task.go` and `flai/internal/taskdone/taskdone.go`. `flai task done` and `flai story start` print it with one function, `printTaskDoneInbox` (`flai/cmd/task_done.go`), so both show the new list.
- An answered thread already reads `awaiting: "you"` in its opener's inbox (`Summarize`). What is new is the line that says to resolve it.

For the story's agent, where the tasks leave room:

- In `transitionAll`, the item, its epic, and the board are saved one after the other. The callback runs after the rules pass and the epic's follow is worked out, and before the first save. It gives back an undo, called when a later save fails. Without that, a failed save would leave threads resolved and the story in progress.
- `ReplyWith` sets the status to `answered` on any entry not the opener's, flai's own notices included. So the status alone does not say a thread is answered. Read the last entry. Leave out one by flai (`FlaiAuthor`) unless it is a confirmation (`ConfirmsByTimeout`).
- Resolve through `threads.Resolve`, and mirror the narrative once after (`MirrorNarrative`), as `archived.go` and `sweep.go` do.
- `flai move --json` and `item_move` already name the threads a cancellation resolves in `resolved_threads`. Use the same field here.
- T-4518 describes the list in the field's `jsonschema` tag in `inbox.go`, and leaves `server.go` to T-4519. Both leave the commands' help to T-4555, since `docs/users/flai-reference.md` is generated from it.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/workitem/rules.go`, `design/conventions/work-management.md`, `design/conventions/strategic-agents.md`, `design/system/flai-cli.md` | Declared. |
| `flai/internal/threads`, `flai/internal/mcpserver` | Declared, folders. Kept because the story declared them. The tasks name their files, which replace them in the story's claim (ADR-0096). |
| `flai/internal/threads/answered.go`, `answered_test.go` | Layout, new. The answered-and-unresolved selection and its resolve, with the TH-1620 fixture. |
| `flai/internal/inbox/inbox.go`, `inbox_test.go`, `flai/internal/mcpserver/task.go`, `task_test.go`, `inbox_test.go`, `flai/internal/taskdone/taskdone.go`, `taskdone_test.go`, `flai/cmd/task_done.go`, `task_done_test.go` | Layout. Criterion 2: the inbox builder and each place that prints it. |
| `flai/internal/workitem/transition.go`, `rules_test.go`, `flai/cmd/move.go`, `move_test.go`, `flai/internal/mcpserver/server.go`, `items_write_test.go` | Layout. Criterion 3: the move's callback and its two callers. |
| `template/root/design/conventions/work-management.md`, `template/root/design/conventions/strategic-agents.md`, `template/CHANGELOG.md` | Co-change. Each convention change lands in the template in the same story, with a changelog line. |
| `docs/users/flai.md` | Co-change. It describes `flai task done`'s output and `flai move`. |
| `docs/users/flai-reference.md` | Co-change, added on 2026-12-28: 20% of these touches' commits, the most of any path not declared. It is generated from the commands' help. T-4555 changes it. |
| `design/system/workflow.md`, `design/system/agent-narrative.md` | Design and co-change, added on 2026-12-28. The first holds the row for the move to review, the second what `inbox` and `task_done` report. T-4555 changes them. |
| `design/adrs/README.md` | Design and co-change, added on 2026-12-28. The generated index, for T-4554's ADR. The ADR's own file joins the touches when it is committed. |

Dropped on 2026-12-28: the declared `template/design/conventions/work-management.md` and `template/design/conventions/strategic-agents.md`, which do not exist. The answer on TH-1636 (proposal 3) confirmed it.

Not taken: the other paths `flai touches suggest` lists. `docs/operators/index.md` and `settings.md` have no new setting to describe, `docs/users/flaiover.md` and `flaiover-dashboard.md` no change on the dashboard, and the rest changed with these files for other reasons.

No folder touch beyond the declared ones. Write each convention change as a bullet of its own: S-1061, S-1064, S-1065, and S-1067 also change `work-management.md` or `strategic-agents.md`.

`after`: none. S-1067 builds on this story's resolve at the move, to resolve flai's own send-back thread there before its new rule checks.

Figures:

- Forecast 1h15m, as `flai forecast` gives it at size 37 (6 criteria, 31 touches). It stands unadjusted, and is the figure the first plan reached by hand.
- Cost of delay: 75 USD a week, as `flai cod` works it out from the 30m of time lost per cycle set on TH-1659, at `planning.hour_rate` 150. It stands unadjusted. With an input of its own, the story takes no share of the value of E-0045, whose input still waits on TH-1627.
- 2026-12-28T22:21:17Z: moved to validate: approved by orchestrator at 2026-12-28T22:20:37Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: a7d214f41fc95f89ad82e00e66b3f009d2be4132
- Lane: S-1062-20261228T222118Z
- Enqueued verified: a7d214f41fc95f89ad82e00e66b3f009d2be4132
- At: 2026-12-28T22:22:10Z

Verdict: all six criteria are met at a7d214f41fc95f89ad82e00e66b3f009d2be4132; the close-out passed at that commit, and no reason not to accept was found.

- 1: design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md
- 2: flai/internal/threads/answered.go, flai/internal/inbox/inbox.go, flai/internal/taskdone/taskdone.go, flai/internal/mcpserver/task.go, flai/cmd/task_done.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/inbox_test.go, flai/internal/mcpserver/task_test.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done_test.go
- 3: flai/internal/workitem/rules.go, flai/internal/workitem/transition.go, flai/internal/mcpserver/server.go, flai/cmd/move.go, flai/internal/threads/answered.go
- 4: design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md
- 5: flai/internal/threads/answered_test.go, flai/cmd/move_test.go, flai/internal/mcpserver/items_write_test.go, flai/internal/workitem/rules_test.go
- 6: design/system/flai-cli.md
