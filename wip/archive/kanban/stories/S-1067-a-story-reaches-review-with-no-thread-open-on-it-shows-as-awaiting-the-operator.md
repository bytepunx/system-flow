---
id: S-1067
type: story
nature: remediation
title: A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock
status: done
parent: E-0045
owner: alex
created: 2026-12-24T17:03:14Z
updated: 2026-12-30T04:16:09Z
transitions:
  - to: ready
    at: 2026-12-29T17:31:27Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-29T21:02:11Z
    by: agent-S-1067
  - to: review
    at: 2026-12-30T03:17:48Z
    by: agent-S-1067
  - to: validate
    at: 2026-12-30T04:07:48Z
    by: flai
  - to: done
    at: 2026-12-30T04:16:09Z
    by: alex
tags: [cli, dashboard, template, conventions]
topics: [threads, acceptance, workflow, strategic-agents]
touches: [flai/internal/workitem/rules.go, flai/internal/workflow/rules.go, flai/internal/serve/statejob.go, flai/internal/serve/verifyjob.go, flai/internal/serve/resolvejob.go, design/workflows/board.md, design/conventions/work-management.md, design/conventions/strategic-agents.md, design/system/workflow.md, design/system/flai-cli.md, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, template/root/design/workflows/board.md, flai/internal/workflow/baseline/board.md, flai/internal/workflow/baseline_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/statejob_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, design/workflows/roles/planner.md, template/root/design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md, template/CHANGELOG.md, design/adrs/README.md, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/cmd/accept.go, flai/internal/workitem/awaiting.go, flai/internal/workitem/awaiting_test.go, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/cmd/board.go, flai/cmd/board_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flaiover/src/lib/server/board.ts, flaiover/src/lib/components/BoardCard.svelte, flaiover/src/lib/components/BoardCard.svelte.test.ts, design/components/flaiover/src/lib/components/BoardCard.examples.json, "flaiover/src/routes/items/[id]/+page.svelte", "flaiover/src/routes/items/[id]/item.svelte.test.ts", flai/internal/serve/forge.go, flai/internal/serve/forgestatus.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/mergequeue/bisect.go, flai/internal/mergequeue/bisect_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/users/flaiover.md, docs/operators/index.md, docs/operators/runbooks/change-the-board.md, design/system/flaiover-dashboard.md, design/system/kluster.md, design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md, flai/internal/mcpserver/folder.go, flai/cmd/queue_test.go, flaiover/src/lib/server/inbox.test.ts, "flaiover/src/routes/api/items/[id]/move/designer.test.ts", flai/cmd/accept_merger.go, flaiover/src/lib/server/board.test.ts]
after: [S-1061, S-1062, S-1063]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 22548
  priced_by: harness
  turns:
    - day: 2026-12-29
      ceremony: 3
      work: 54
    - day: 2026-12-30
      ceremony: 2
      test_runs: 1
      work: 121
  subagents:
    - type: general-purpose
      runs: 12
      calls: 554
      cost: 31.8417
      last: 2026-12-30T02:35:56Z
    - type: verifier
      runs: 3
      calls: 41
      cost: 2.3793
      last: 2026-12-30T03:09:43Z
  models:
    - model: claude-opus-5-5
      input: 3265
      output: 479184
      cache_read: 101085487
      cache_write: 4220522
      cost: 52.2734
    - model: claude-sonnet-5-6
      input: 92
      output: 40807
      cache_read: 5272343
      cache_write: 577532
      cost: 2.3793
  strategic:
    - kind: planner
      seconds: 599
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 46
          output: 31526
          cache_read: 1818953
          cache_write: 138495
          cost: 0.1497
        - model: claude-opus-5-6
          input: 52
          output: 50009
          cache_read: 8307852
          cache_write: 423114
          cost: 6.0469
    - kind: orchestrator
      seconds: 659
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 7
          output: 45
          cache_read: 245625
          cache_write: 32173
          cost: 0.1057
        - model: claude-opus-5-6
          input: 90
          output: 602
          cache_read: 3716301
          cache_write: 634943
          cost: 5.0309
        - model: claude-sonnet-5-6
          input: 66
          output: 301
          cache_read: 4677646
          cache_write: 466632
          cost: 2.7617
cost_of_delay:
  inputs:
    time_lost_per_cycle: 45m
    by: orchestrator
    at: 2026-12-28T20:18:11Z
  value: 112.5
  by: planner-S-1067
  at: 2026-12-28T20:21:36Z
forecast:
  duration: 3h
  delivery: 2026-12-30T00:00:00Z
  basis: "Its own forecast of 3h; 1st in the pull order with an in-progress limit of 4, behind S-1014, S-1070, S-1071 and S-1078."
  by: flai
  at: 2026-12-29T20:37:17Z
finalized:
  by: orchestrator
  at: 2026-12-28T20:22:56Z
evidence:
  - criterion: "The move from `in-progress` to `review` refuses while a thread on the story or one of its tasks is open or answered and not resolved. The refusal names each thread and whom it awaits. `design/workflows/board.md`, the template's copy, and the baseline workflow flai carries put the rule on that move, by widening `no-open-question` (`flai/internal/workitem/rules.go`), which reads only the narrative's own questions today, or by a rule of its own."
    commit: a7bdc75fa6f7a43deed77069173a8891344f0cb3
    files: [flai/internal/workitem/rules.go, flai/internal/workitem/transition.go, flai/internal/threads/threads.go, flai/internal/mcpserver/server.go, flai/cmd/move.go]
    test: "TestMoveToReviewRefusesWhileAThreadOnItIsNotResolved, TestItemMoveToReviewRefusesWhileAThreadOnItIsNotResolved; close-out passed at a7bdc75"
    by: agent-S-1067
    at: 2026-12-30T03:17:28Z
  - criterion: "While a thread on a story in progress awaits the operator, whoever opened it, the board card, the story's page, `flai board`, and `inbox` show the story as awaiting the operator on TH-nnnn. The block flai serve writes today only for an agent that ended asking (ADR-0205) covers such a thread too, and the story keeps its place in progress."
    commit: a7bdc75fa6f7a43deed77069173a8891344f0cb3
    files: [flai/internal/serve/agents_launch.go, flai/internal/workitem/awaiting.go, flai/internal/workitem/boardview.go, flai/cmd/board.go, flai/internal/inbox/inbox.go, flaiover/src/lib/components/BoardCard.svelte, "flaiover/src/routes/items/[id]/+page.svelte", flaiover/src/lib/server/board.ts]
    test: "TestAThreadAwaitingTheOperatorBlocksAStoryInProgressUntilItIsAnswered, TestTheAwaitingBlockLeavesAloneWhatIsNotItsOwn, TestTheInboxListsTheStoriesAwaitingTheOperator, BoardCard and board.test.ts; close-out passed at a7bdc75"
    by: agent-S-1067
    at: 2026-12-30T03:17:28Z
  - criterion: "flai serve's send-back thread, from the validating lane's job (such as TH-1621) and from a rebase and resolve, resolves when the story's agent moves the story back to `review` with the fix, not when it enters `validate`. A test replays S-1029 (a lane entry whose rebase stopped, the agent's fix, the move to review) and finds the story approvable, with no thread holding it."
    commit: a7bdc75fa6f7a43deed77069173a8891344f0cb3
    files: [flai/internal/sendback/sendback.go, flai/internal/mcpserver/server.go, flai/internal/serve/agents_restart.go, flai/internal/serve/statejob.go, flai/internal/serve/resolvejob.go]
    test: "TestTheMoveBackToReviewResolvesTheStateJobsSendBack (replays S-1029), TestARebaseStoppedThreadWaitsForTheRebaseInTheWorktree; close-out passed at a7bdc75"
    by: agent-S-1067
    at: 2026-12-30T03:17:28Z
  - criterion: "`work-management.md` and `strategic-agents.md`, and their template copies, say that no criterion is written that only review, the lane, or the acceptance can meet, such as \"the operator accepts\", \"passes in validate\", or \"lands on main\", since every story passes those gates anyway. The planner's role file says so too. The orchestrator's only thread on a story in review is a finding, which the operator's reply sends back (S-1061)."
    commit: a7bdc75fa6f7a43deed77069173a8891344f0cb3
    files: [design/conventions/work-management.md, design/conventions/strategic-agents.md, template/root/design/conventions/work-management.md, template/root/design/conventions/strategic-agents.md, design/workflows/roles/planner.md, flai/internal/roles/baseline/planner.md]
    test: flai check and the template tier of the close-out at a7bdc75
    by: agent-S-1067
    at: 2026-12-30T03:17:28Z
  - criterion: "Tests cover the success path and its failure paths: the move to review is refused while a thread is open and while one is answered, and passes once both are resolved; a thread on a task refuses it too; a story whose thread awaits the operator shows as awaiting and stays in progress; a send-back thread is resolved by the move back to review and not by a move to validate that is refused; a thread that cannot be read refuses the move, saying so."
    commit: a7bdc75fa6f7a43deed77069173a8891344f0cb3
    files: [flai/cmd/move_test.go, flai/internal/mcpserver/items_write_test.go, flai/internal/serve/agents_test.go, flai/internal/sendback/sendback_test.go]
    test: TestMoveToReviewRefusesWhileAThreadOnItIsNotResolved, TestItemMoveToReviewRefusesWhileAThreadOnItIsNotResolved, TestAThreadAwaitingTheOperatorBlocksAStoryInProgressUntilItIsAnswered, TestTheMoveBackToReviewResolvesTheSendBacksThread, TestARefusedMoveResolvesNoSendBack
    by: agent-S-1067
    at: 2026-12-30T03:17:28Z
  - criterion: "`design/system/workflow.md` and `design/system/flai-cli.md` describe the rule, the awaiting status, and when the send-back thread resolves."
    commit: a7bdc75fa6f7a43deed77069173a8891344f0cb3
    files: [design/system/workflow.md, design/system/flai-cli.md]
    test: markdown tier (flai test on the docs at a7bdc75) and the close-out at a7bdc75
    by: agent-S-1067
    at: 2026-12-30T03:17:28Z
---
# S-1067 A story reaches review with no thread open on it, shows as awaiting the operator while one waits, and flai's send-back thread resolves when the story goes back to review, ending S-1029's deadlock

## Goal

Threads are settled while a story is in progress, not in review or in the validating lane. A story whose question waits on the operator stays in progress, shown as awaiting the operator, and goes to review only once every thread on it and its tasks is resolved. Review and the lane always gate a story's landing, so no criterion and no thread waits for them. In particular, flai serve's own send-back thread no longer waits on a step that its being open prevents.

## Acceptance criteria

- [x] The move from `in-progress` to `review` refuses while a thread on the story or one of its tasks is open or answered and not resolved. The refusal names each thread and whom it awaits. `design/workflows/board.md`, the template's copy, and the baseline workflow flai carries put the rule on that move, by widening `no-open-question` (`flai/internal/workitem/rules.go`), which reads only the narrative's own questions today, or by a rule of its own.
- [x] While a thread on a story in progress awaits the operator, whoever opened it, the board card, the story's page, `flai board`, and `inbox` show the story as awaiting the operator on TH-nnnn. The block flai serve writes today only for an agent that ended asking (ADR-0205) covers such a thread too, and the story keeps its place in progress.
- [x] flai serve's send-back thread, from the validating lane's job (such as TH-1621) and from a rebase and resolve, resolves when the story's agent moves the story back to `review` with the fix, not when it enters `validate`. A test replays S-1029 (a lane entry whose rebase stopped, the agent's fix, the move to review) and finds the story approvable, with no thread holding it.
- [x] `work-management.md` and `strategic-agents.md`, and their template copies, say that no criterion is written that only review, the lane, or the acceptance can meet, such as "the operator accepts", "passes in validate", or "lands on main", since every story passes those gates anyway. The planner's role file says so too. The orchestrator's only thread on a story in review is a finding, which the operator's reply sends back (S-1061).
- [x] Tests cover the success path and its failure paths: the move to review is refused while a thread is open and while one is answered, and passes once both are resolved; a thread on a task refuses it too; a story whose thread awaits the operator shows as awaiting and stays in progress; a send-back thread is resolved by the move back to review and not by a move to validate that is refused; a thread that cannot be read refuses the move, saying so.
- [x] `design/system/workflow.md` and `design/system/flai-cli.md` describe the rule, the awaiting status, and when the send-back thread resolves.

## Tasks
- T-4541 A move rule refuses the move to review while a thread on the story or one of its tasks is open or answered and not resolved
- T-4542 flai serve's send-back thread says it resolves once the story is back in review, and the move back to review resolves it
- T-4543 flai serve blocks a story in progress as awaiting the operator while any thread on it awaits the operator, whoever opened it
- T-4544 The conventions and the planner's role file say no criterion is written that only review, the lane, or the acceptance can meet
- T-4545 This board, the template's board, and the baseline flai carries name the thread rule on the move to review
- T-4546 The workflow and CLI designs describe the thread rule on the move to review, the awaiting status, and when the send-back thread resolves
- T-4570 An ADR records the thread rule on the move to review, who resolves each kind of thread before it, and the awaiting block on a story whose agent runs
- T-4571 flai board, the board's cards, and inbox name the thread a story in progress awaits the operator on
- T-4572 The board card and the story's page show a story as awaiting the operator on the thread, linked to it
- T-4573 The orchestrator's finding is resolved by the story's agent before the move back to review, in the conventions and in what the agent is told
- T-4574 The forge, merge queue, and kluster send-back threads are resolved by the move back to review too, so none of them holds it
- T-4575 The help of flai move, the user and operator guides, and the dashboard design describe the thread rule, the awaiting status, and the send-back's resolve
- T-4655 flai's Rebase stopped thread resolves at the move back to review, and an agent sent back on the operator's own thread leaves it to them
- T-4656 flaiover's tests of the built flai settle the fixture's thread on S-004 before its move to review
- T-4657 The review's findings: stale thread texts, a misplaced doc comment, the updated dates, a test of the board's pass-through, and the Rebase stopped thread waiting for the rebase
- T-4658 A send-back thread the agent asked the operator on blocks the story as awaiting them, and only flai's newest entry leaves it out

## Notes

Asked for by the operator on 2026-12-24 (conversation c-20261224T163455Z-f827cd, item 7). It waits for S-1061, S-1062, and S-1063, which settle the threads this story then requires settled before review.

The circle: S-1029's lane entry rebase stopped at 2026-12-24T06:41Z. flai serve opened TH-1621, which says flai serve resolves it "once S-1029 is back in validate", and sent the story back. The agent fixed it and moved it to review at 07:06:47Z. An open thread blocks the approval into validate, and the orchestrator may not resolve a thread it did not open (TH-1622). S-1029 is still in review now, held by TH-1621. Settling S-1029 itself is the operator's: resolve TH-1621, or send S-1029 back for the stale text TH-1622 lists.

The move to review's rules today are `has-task`, `no-open-question`, `clean-worktree`, `criteria-ticked`, and `kluster-verified` (`design/workflows/board.md`). `no-open-question` skips the threads mirrored into the narrative, which is how S-1058 reached review with TH-1620 open.

### Planning

Planned by planner-E-0045 on 2026-12-24. Revisited by planner-S-1067 on 2026-12-28 against the code on main and the branches of S-1061 and S-1062.

What the code does today:

- `no-open-question` (`flai/internal/workitem/rules.go`) skips the threads mirrored into the narrative. `workitem` cannot import `threads`, so the threads reach the rule as a callback in `MoveChecks` and `MoveOptions`, set in `flai/cmd/move.go` and the MCP `item_move` handler (`flai/internal/mcpserver/server.go`). The dashboard's move runs `flai move`, so it gets the callback too. Without a callback the rule says nothing, so a caller that sets none is let through.
- An older flai refuses to open a project whose board names a rule it does not know (I-0518). This repository's board lacks `rebased` for that reason. Widening `no-open-question`, which all three boards name, needs no change to a board.
- S-1062's resolve at the move (its ADR-0403) runs after the move's rules pass. So the rule must pass over each thread that the resolve is about to settle, or it refuses what the move would have resolved.
- `resolveAcceptSentBack` (`flai/internal/serve/agents_restart.go`) resolves a state job's thread only once the story is back in that state. That is S-1029's circle.
- The threads of a forge's failed check, of a failed push, of a failing batch, and of a failed deploy or checks run also resolve only in review. The new rule would hold each story they are on in progress for good (T-4574).
- S-1061 has the orchestrator resolve its finding once the story is back in review, which the new rule would never allow (T-4573).
- `blockAsked` (`flai/internal/serve/agents_launch.go`) blocks a story only when its agent ended asking. Six starters in `agents_restart.go` skip a blocked story, so a wider block would stop starts that happen today.
- The earlier plan assumed that the card, `flai board`, and `inbox` show a block's reason. They do not. The card and `flai board` say only `BLOCKED`, the page gives the reason in its History section alone, and the MCP `inbox` lists no blocked story in progress. T-4571 and T-4572 add it.

For the story's agent, where the tasks leave room:

- T-4541: `flai move`'s help is T-4575's, since `docs/users/flai-reference.md` is generated from it.
- T-4542: `verifyjob.go`, which the story declared, holds no words on when a thread resolves.
- T-4545: if T-4570 widens `no-open-question`, no board changes and only the baseline's test is left. The task says what to do then.

Touches, where each came from:

| Touch | Source |
|-------|--------|
| `flai/internal/workitem/rules.go`, `flai/internal/workflow/rules.go`, `flai/internal/serve/statejob.go`, `verifyjob.go`, `resolvejob.go`, `design/workflows/board.md`, `design/conventions/work-management.md`, `strategic-agents.md`, `design/system/workflow.md`, `design/system/flai-cli.md` | Declared. No task changes `verifyjob.go`; it is kept because the story declared it. |
| `flai/internal/workflow/rules_test.go`, `flai/internal/workitem/rules_test.go`, `transition.go`, `flai/cmd/move.go`, `move_test.go`, `flai/internal/mcpserver/server.go`, `items_write_test.go`, `flai/internal/threads/threads.go`, `threads_test.go` | Layout. Criterion 1: the rule, its callback, its two callers, and the threads on a story. |
| `template/root/design/workflows/board.md`, `flai/internal/workflow/baseline/board.md`, `baseline_test.go` | Layout. Criterion 1: the template's board and the baseline. |
| `flai/internal/serve/agents_restart.go`, `agents_restart_test.go`, `statejob_test.go`, `resolvejob_test.go`, `flai/internal/sendback/sendback.go`, `sendback_test.go`, `flai/internal/threads/answered.go`, `answered_test.go` | Layout. Criterion 3: when the send-back thread resolves, and what its text says. `answered.go` is S-1062's. |
| `flai/internal/harness/harness.go`, `harness_test.go`, `flai/cmd/accept.go` | Layout, added on 2026-12-28. What the agent sent back is told, and the words on a repeated send-back. |
| `flai/internal/serve/forge.go`, `forgestatus.go`, `kluster.go`, `flai/internal/mergequeue/bisect.go`, and their tests | Layout, added on 2026-12-28. The other send-back threads (T-4574). |
| `flai/internal/serve/agents_launch.go`, `agents_test.go` | Layout. Criterion 2: the awaiting block. |
| `flai/internal/workitem/awaiting.go`, `boardview.go`, `flai/cmd/board.go`, `flai/internal/inbox/inbox.go`, and their tests | Layout, added on 2026-12-28. Criterion 2: what `flai board`, the card's data, and `inbox` show. `awaiting.go` is new. |
| `flaiover/src/lib/server/board.ts`, `BoardCard.svelte`, its test, and its examples file, the board page and the item page with their tests | Layout, added on 2026-12-28. Criterion 2: the card and the story's page. |
| `template/root/design/conventions/work-management.md`, `strategic-agents.md`, the planner's role file in its three copies, `template/CHANGELOG.md` | Co-change and design. Criterion 4. |
| `design/adrs/README.md` | Co-change, added on 2026-12-28. T-4570's ADR; its own file has no name yet. |
| `docs/users/flai.md`, `flai-reference.md`, `flaiover.md`, `docs/operators/index.md`, `design/system/flaiover-dashboard.md` | Co-change, added on 2026-12-28. Each states a behaviour this story changes. |
| `docs/operators/runbooks/change-the-board.md`, `design/system/kluster.md` | Design, added on 2026-12-28. The rules of the move, and the kluster's failure threads. |

Dropped on 2026-12-28: the declared `template/design/workflows/board.md`, `template/design/conventions/work-management.md`, and `template/design/conventions/strategic-agents.md`, which do not exist. The answer on TH-1636 (proposal 3) confirmed it.

Not taken: the other paths `flai touches suggest` lists, such as `docs/operators/settings.md`, `design/system/project-manifest.md`, and `design/system/strategic-agents.md`. The story adds no setting and no manifest key.

No folder touch. Write each convention change as a bullet of its own, and the planner role's change as a sentence of its own: S-1061, S-1062, S-1064, S-1065, and S-1069 change some of the same files.

`after`:

- S-1062: this story reads S-1062's resolve at the move to review: the callback in `MoveChecks` and `flai/internal/threads/answered.go`. It widens that resolve to flai's own send-back threads.
- S-1061: this story reads S-1061's send-back on the operator's reply, the prompt it gives the agent, and its rule for the orchestrator's finding, which T-4573 changes.
- S-1063: this story reads S-1063's owner rule (`flai/internal/threads/owner.go`) to name whom each thread awaits in the refusal. It relies on S-1063's wake on any reply to bring the agent back to a story its thread kept in progress.

Figures:

- Forecast 3h, as `flai forecast` gives it at size 79 (6 criteria, 73 touches). It stands unadjusted. It was 1h30m at 41 touches. The six new tasks cover what the earlier plan assumed to be there, and the threads the new rule would otherwise hold for good. Delivery is flai's date for it.
- Cost of delay: 112.50 USD a week, as `flai cod` works it out from the 45m of time lost per cycle set on TH-1672, at `planning.hour_rate` 150. It stands unadjusted. With an input of its own, the story takes no share of the value of E-0045, whose input still waits on TH-1627.
- At 3h the story is large. It is kept whole, as TH-1673 answered: the rule and the awaiting status explain each other, share an ADR and the designs, and are ordered by the layers (D-0542).
- 2026-12-30T04:07:48Z: moved to validate: approved by alex at 2026-12-30T04:06:50Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)
