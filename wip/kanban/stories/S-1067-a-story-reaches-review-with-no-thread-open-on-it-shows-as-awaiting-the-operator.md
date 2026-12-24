---
id: S-1067
type: story
nature: remediation
title: A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock
status: backlog
parent: E-0045
owner: alex
created: 2026-12-24T17:03:14Z
updated: 2026-12-24T17:52:37Z
transitions: []
tags: [cli, dashboard, template, conventions]
topics: [threads, acceptance, workflow, strategic-agents]
touches: [flai/internal/workitem/rules.go, flai/internal/workflow/rules.go, flai/internal/serve/statejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/resolvejob.go, design/workflows/board.md, template/design/workflows/board.md, design/conventions/work-management.md, template/design/conventions/work-management.md, design/conventions/strategic-agents.md, template/design/conventions/strategic-agents.md, design/system/workflow.md, design/system/flai-cli.md, flai/internal/workflow/rules_test.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, template/root/design/workflows/board.md, flai/internal/workflow/baseline/board.md, flai/internal/workflow/baseline_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/statejob_test.go, flai/internal/serve/resolvejob_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, template/CHANGELOG.md]
after: [S-1061, S-1062, S-1063]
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
      seconds: 21
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 7
          output: 45
          cache_read: 245625
          cache_write: 32173
          cost: 0.1057
draft: true
forecast:
  duration: 1h30m
  delivery: 2026-12-25T18:57:00Z
  basis: "Its own forecast of 1h30m; 41st in the pull order with an in-progress limit of 4, behind S-1014, S-1034, S-1035, S-0241, S-1036, S-1038, S-1039, S-1040, S-1041, S-1042, S-1043, S-0997, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1044, S-1045, S-1046, S-1047, S-1048, S-1049, S-1050, S-1051, S-1052, S-1053, S-1054, S-1055, S-1056, S-1057, S-1060, S-1061, S-1062, S-1063, S-1064, S-1065 and S-1066."
  by: flai
  at: 2026-12-24T17:52:37Z
---
# S-1067 A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock

## Goal

Threads are settled while a story is in progress, not in review or in the validating lane. A story whose question waits on the operator stays in progress, shown as awaiting the operator, and goes to review only once every thread on it and its tasks is resolved. Review and the lane always gate a story's landing, so no criterion and no thread waits for them. In particular, flai serve's own send-back thread no longer waits on a step that its being open prevents.

## Acceptance criteria

- [ ] The move from `in-progress` to `review` refuses while a thread on the story or one of its tasks is open or answered and not resolved. The refusal names each thread and whom it awaits. `design/workflows/board.md`, the template's copy, and the baseline workflow flai carries put the rule on that move, by widening `no-open-question` (`flai/internal/workitem/rules.go`), which reads only the narrative's own questions today, or by a rule of its own.
- [ ] While a thread on a story in progress awaits the operator, whoever opened it, the board card, the story's page, `flai board`, and `inbox` show the story as awaiting the operator on TH-nnnn. The block flai serve writes today only for an agent that ended asking (ADR-0205) covers such a thread too, and the story keeps its place in progress.
- [ ] flai serve's send-back thread, from the validating lane's job (such as TH-1621) and from a rebase and resolve, resolves when the story's agent moves the story back to `review` with the fix, not when it enters `validate`. A test replays S-1029 (a lane entry whose rebase stopped, the agent's fix, the move to review) and finds the story approvable, with no thread holding it.
- [ ] `work-management.md` and `strategic-agents.md`, and their template copies, say that no criterion is written that only review, the lane, or the acceptance can meet, such as "the operator accepts", "passes in validate", or "lands on main", since every story passes those gates anyway. The planner's role file says so too. The orchestrator's only thread on a story in review is a finding, which the operator's reply sends back (S-1061).
- [ ] Tests cover the success path and its failure paths: the move to review is refused while a thread is open and while one is answered, and passes once both are resolved; a thread on a task refuses it too; a story whose thread awaits the operator shows as awaiting and stays in progress; a send-back thread is resolved by the move back to review and not by a move to validate that is refused; a thread that cannot be read refuses the move, saying so.
- [ ] `design/system/workflow.md` and `design/system/flai-cli.md` describe the rule, the awaiting status, and when the send-back thread resolves.

## Tasks
- T-4541 A move rule refuses the move to review while a thread on the story or one of its tasks is open or answered and not resolved
- T-4542 flai serve's send-back thread says it resolves once the story is back in review, and the move back to review resolves it
- T-4543 flai serve blocks a story in progress as awaiting the operator while any thread on it awaits the operator, whoever opened it
- T-4544 The conventions and the planner's role file say no criterion is written that only review, the lane, or the acceptance can meet
- T-4545 This board, the template's board, and the baseline flai carries name the thread rule on the move to review
- T-4546 The workflow and CLI designs describe the thread rule on the move to review, the awaiting status, and when the send-back thread resolves

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 7). It waits for S-1061, S-1062, and S-1063, which settle the threads this story then requires settled before review.

The circle: S-1029's lane entry rebase stopped at 2026-12-24T06:41Z. flai serve opened TH-1621, which says flai serve resolves it "once S-1029 is back in validate", and sent the story back. The agent fixed it and moved it to review at 07:06:47Z. An open thread blocks the approval into validate, and the orchestrator may not resolve a thread it did not open (TH-1622). S-1029 is still in review now, held by TH-1621. Settling S-1029 itself is the operator's: resolve TH-1621, or send S-1029 back for the stale text TH-1622 lists.

The move to review's rules today are `has-task`, `no-open-question`, `clean-worktree`, `criteria-ticked`, and `kluster-verified` (`design/workflows/board.md`). `no-open-question` skips the threads mirrored into the narrative, which is how S-1058 reached review with TH-1620 open.

### Planning

Planned by planner-E-0045 on 2026-12-24, from the code as an explorer read it.

What the code does today:

- `no-open-question` (`flai/internal/workitem/rules.go`) reads `OpenQuestions` (`narrative.go`), which skips the block between the `threads:start` and `threads:end` markers. `workitem` cannot import `threads`, so a thread rule reaches the move as a callback in `MoveChecks` and `MoveOptions`, set in `flai/cmd/move.go` and the MCP `item_move` handler (`flai/internal/mcpserver/server.go`).
- The acceptance's `thread_open` check (`flai/internal/preview/orchestrator.go`) and the queue's (`flai/internal/mergequeue/eligible.go`) match threads by `Anchor.Item` only. A thread anchored on the story's narrative escapes them, though ADR-0377 counts it as on the story. The new rule counts it. The plan thread proposes fixing the other two in a story of their own.
- `resolveAcceptSentBack` (`flai/internal/serve/agents_restart.go`) resolves a state job's send-back thread only once the story is back in that state. The thread's text, "once S-nnnn is back in validate", comes from `threadText` in `statejob.go`, and the other send-backs' texts from `resolvejob.go` and `flai/internal/sendback/sendback.go`.
- `blockAsked` (`flai/internal/serve/agents_launch.go`) blocks a story with `awaiting the operator on TH-nnnn` only when its agent ended asking. The board card, `flai board`, and `inbox` already show a block's reason, so widening the block shows the awaiting status there. That is an assumption; the agent checks it.
- This repository's `design/workflows/board.md` lists the move to review's rules without `rebased`, which the template's copy and the baseline carry. That gap is outside this story. The plan thread names it.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/workitem/rules.go`, `flai/internal/workflow/rules.go`, `flai/internal/serve/statejob.go`, `verifyjob.go`, `resolvejob.go`, `design/workflows/board.md`, `design/conventions/work-management.md`, `strategic-agents.md`, `design/system/workflow.md`, `design/system/flai-cli.md` | Declared. |
| `template/design/workflows/board.md`, `template/design/conventions/work-management.md`, `template/design/conventions/strategic-agents.md` | Declared. No such paths exist: the template's copies are under `template/root/design/`, added below. Kept since the story declared them. The plan thread proposes dropping them. |
| `flai/internal/workflow/rules_test.go`, `flai/internal/workitem/rules_test.go`, `transition.go`, `flai/cmd/move.go`, `move_test.go`, `flai/internal/mcpserver/server.go`, `items_write_test.go`, `flai/internal/threads/threads.go`, `threads_test.go` | Layout. Criterion 1: the rule, its callback, its two callers, and the threads on a story. |
| `template/root/design/workflows/board.md`, `flai/internal/workflow/baseline/board.md`, `baseline_test.go` | Layout. Criterion 1: the template's board and the baseline flai carries. |
| `flai/internal/serve/agents_restart.go`, `agents_restart_test.go`, `statejob_test.go`, `resolvejob_test.go`, `flai/internal/sendback/sendback.go`, `sendback_test.go` | Layout. Criterion 3: when the send-back thread resolves, and what its text says. |
| `flai/internal/threads/answered.go`, `answered_test.go` | Layout. S-1062's resolve at the move, widened to resolve flai's own send-back threads there before the new rule checks. |
| `flai/internal/serve/agents_launch.go`, `agents_test.go` | Layout. Criterion 2: the awaiting block. |
| `template/root/design/conventions/work-management.md`, `strategic-agents.md`, `design/workflows/roles/planner.md`, `template/root/design/workflows/roles/planner.md`, `flai/internal/roles/baseline/planner.md`, `template/CHANGELOG.md` | Co-change and design. Criterion 4's conventions, their template copies, and the planner's role file in its three copies. |

No folder touch. Write each convention change as a bullet of its own, and the planner role's change as a sentence of its own: S-1061, S-1062, S-1064, and S-1065 change the same files.

`after`:

- S-1062: this story reads S-1062's resolve at the move to review: the callback in `MoveChecks` and `flai/internal/threads/answered.go`. It widens that resolve to flai's own send-back threads, so that they are resolved before its new rule refuses the move.
- S-1061: this story's conventions state S-1061's decision, that the operator's reply on a thread on a story in review sends the story back (criterion 4). Without that send-back, the orchestrator's finding would sit in review, which the new rule cannot reach.
- S-1063: this story's rule keeps a story in progress until every thread on it is resolved. It relies on S-1063's wake on any reply to bring the agent back to resolve a thread it did not open, and reads S-1063's owner rule (`flai/internal/threads/owner.go`) to name whom each thread awaits in the refusal.

Figures:

- Forecast 1h30m, raised from `flai forecast`'s 44m at size 19 (6 criteria, 13 touches). The plan names 41 touches. The rule runs through two callers, three board files, the send-back's resolve with an S-1029 replay, the awaiting block, and conventions with the planner's role file.
- Cost of delay: none yet. Neither this story nor E-0045 has inputs, so `flai cod` refuses. The input is asked for on TH-1627, on the epic.
