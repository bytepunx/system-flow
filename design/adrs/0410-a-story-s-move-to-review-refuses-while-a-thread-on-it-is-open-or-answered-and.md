---
id: ADR-0410
title: "A story's move to review refuses while a thread on it is open or answered and not resolved, each kind of thread is settled before that move, and a story whose thread awaits the operator is blocked as awaiting them in progress"
status: accepted
date: 2026-12-29
supersedes: []
superseded_by: []
refines: [ADR-0108, ADR-0205, ADR-0248, ADR-0301, ADR-0312, ADR-0360, ADR-0403]
topics: [threads, workflow, acceptance, cli]
---

# ADR-0410 A story's move to review refuses while a thread on it is open or answered and not resolved, each kind of thread is settled before that move, and a story whose thread awaits the operator is blocked as awaiting them in progress

## Context

A story's move to review passes while threads on it are still open. Some of them can only be settled once the story is in review. One of them can never be settled at all.

S-1029 shows the circle:

- The validating lane's entry rebase of S-1029 stopped at 2026-12-24T06:41Z.
- flai serve opened TH-1621 and sent the story back. TH-1621 said flai serve resolves it once S-1029 is back in validate.
- The agent fixed the branch and moved S-1029 to review at 07:06:47Z.
- An open thread holds the approval into validate. So S-1029 could not get back into validate, and TH-1621 could not resolve.
- The orchestrator may not resolve a thread it did not open (TH-1622). Only the operator could end the circle by hand.

The same shape is in every send-back of flai's. The acceptance's send-back ([ADR-0248](0248-every-acceptance-commits-the-main-checkout-s-uncommitted-files-under-wip-design.md)) and the rebase and resolve job's resolve their thread once the story is back in review. A state job's thread ([ADR-0312](0312-a-tier-belongs-to-a-suite-and-the-workflow-file-names-the-suites-a-transition.md) §4) resolves once the story is back in the state the job ran for. The forge's failed check and requested change, the merge queue's failing batch, and the kluster's failed deploy or checks run resolve in review too. S-1061 has the orchestrator resolve its finding once the story is back in review.

The move to review's rule `no-open-question` (`flai/internal/workitem/rules.go`) reads only the bullets of the narrative's `## Open questions`. It skips the threads flai mirrors there. That is how S-1058 reached review with TH-1620 open.

[ADR-0205](0205-flai-serve-reminds-the-operator-of-a-thread-that-awaits-them-past-threads.md) §5 blocks a story as `awaiting the operator on TH-nnnn` only when its agent ended asking. A thread that awaits the operator while the agent runs, or after it ended otherwise, marks nothing.

The rules a board names come from a vocabulary flai implements ([ADR-0301](0301-the-board-is-a-workflow-file-design-workflows-board-md-whose-front-matter-names.md) §4). An older flai refuses to open a project whose board names a rule it does not know ([I-0518](../issues/I-0518-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md)). This repository's board, the template's board, and the baseline flai carries already name `no-open-question` on the move to review.

The operator asked on 2026-12-24 that threads be settled while a story is in progress, not in review or the validating lane. TH-1673 approved decisions 2 to 4 below.

## Decision

**A story goes to review only with every thread on it settled. `no-open-question` refuses the move while a thread on the story, on a task of it, or on its narrative is open or answered and not resolved. Each kind of thread has someone who settles it before that move, and none waits for the story to be back in review. While a thread on a story in progress awaits the operator, flai serve blocks the story as awaiting the operator on it, and the story stays in progress.** This refines ADR-0108, ADR-0205, ADR-0248, ADR-0301, ADR-0312, ADR-0360, and ADR-0403. The rest of each stands.

### 1. The rule is `no-open-question`, widened

- The rule keeps what it reads today: the bullets of the narrative's own `## Open questions`.
- It also reads every thread on the story, on one of its tasks, or on its narrative, as `threads.StoryOf` finds the story ([ADR-0377](0377-a-thread-flai-moves-to-system-flow-yaml-names-its-story-a-thread-on-a-story-s.md) §2). A thread that is open, or answered and not resolved, refuses the move.
- It passes over each thread the move itself resolves. [ADR-0403](0403-a-story-s-move-to-review-resolves-each-answered-thread-its-agent-opened-on-it.md)'s resolve runs after the rules pass, so the rule uses the same selection as that resolve. The selection holds ADR-0403 §1's threads and the send-backs of §2 below whose condition holds.
- The refusal names each thread, its title, and whom it awaits. Whom it awaits is what `inbox.Summarize` says ([ADR-0181](0181-a-thread-awaits-an-agent-only-when-the-agent-takes-part-in-it-or-it-is-on-the.md)), with the owner by S-1063's owner rule, `threads.OwnerOf` ([ADR-0407](0407-a-thread-on-a-started-story-is-its-agent-s-and-any-other-its-opener-s-and-an.md) §1).
- A thread file that cannot be read refuses the move. The refusal names the file and the error.
- The threads reach the rule through the callback in `workitem.MoveChecks` and `MoveOptions` that ADR-0403 §3 added, since `workitem` cannot import `threads`. `flai move` and the MCP tool `item_move` set it, and the dashboard's move runs `flai move`. flai serve's own moves through `TransitionAll` pass no checks, as before.
- No board changes. The three boards keep `no-open-question` on the move to review, at the severity each gives it.

### 2. Who settles each kind of thread before the move to review

No thread waits for the story to be back in review.

| Thread | Who settles it | When |
|--------|----------------|------|
| The story's agent's own | The agent, or the move to review by ADR-0403 | The agent resolves it once the answer is carried out. The move resolves it when it is answered and the agent did not. One that still awaits an answer holds the move. |
| The operator's own thread on the story | The operator | The agent does what it asks and replies with what it changed and the commit. The story then waits in progress, awaiting the operator on it (§3), until the operator resolves it. |
| A send-back of flai's | The move back to review | See below. |
| The orchestrator's finding | The story's agent | Once the agent has replied on it with the fix and the commit, before the move back to review. |
| A planner's | The orchestrator or the operator | As ADR-0403 has it. It does not wait for review. While it holds the move, the agent asks on it. |
| A job's wait (`jobwait.go`) | flai serve | Once the job no longer waits or has ended. A send-back ends the job, so flai serve's next look resolves it. One still open at the move holds it like any other. |
| The agent past its restarts (`stopRestarting`) | The move to review | The thread asks the operator to restart the agent. The move shows that an agent went on, so it resolves the thread, with a reason naming the move. |

flai's send-backs are these:

- the validating lane's state job, whatever step failed;
- the acceptance's send-back and the rebase and resolve job's;
- the forge's failed required check, its requested change, and its failed push or pull request;
- the merge queue's failing batch;
- the kluster's failed deploy or checks run.

The move back to review resolves each, as its mover, with a reason that names the move. A send-back that asks for a new commit resolves only when the branch's head differs from the head that failed: the forge's failed check and requested change, and the merge queue's failing batch. At the same head it stays open and refuses the move. A `Rebase stopped` thread ([ADR-0401](0401-when-main-s-head-moves-flai-serve-rebases-each-story-waiting-before-the.md) §3) on a story its agent sent back resolves at the move only when no rebase waits in the worktree. The thread's text says when it resolves, in these words.

The orchestrator's finding changes what S-1061 wrote. S-1061 had the orchestrator resolve its finding once the story was back in review. Now the story's agent resolves it before the move. The orchestrator checks the new head once the story is back in review. If the finding stands, it opens a new thread.

### 3. The awaiting block covers every thread that awaits the operator

- ADR-0205 §5's block, `awaiting the operator on TH-nnnn`, now covers any thread on a story in progress, on one of its tasks, or on its narrative that awaits the operator, whoever opened it.
- flai's own send-back threads that ask the agent for a fix (§2) do not count while flai wrote their newest entry. Once the agent writes on one, it awaits the operator and counts like any other.
- It holds while the agent runs, after the agent ended asking, and after it ended any other way.
- flai serve releases the block when no thread on the story awaits the operator. When another such thread remains, flai serve closes the interval and opens one that names it.
- The story stays in progress and counts to the in-progress limit.
- flai serve's own awaiting block does not stop an automatic restart ([ADR-0108](0108-flai-serve-restarts-a-story-s-agent-that-ended-with-its-story-in-progress-up-to.md)), a send-back's start, or a start on a reply (ADR-0407 §3). Each still needs its own conditions. Only a block an agent or the operator wrote stops them, as today.
- `flai board`, the board's card, the story's page, and `inbox` show the block's reason and its thread.

### 4. A repeated send-back holds the story in progress

- A repeated send-back's thread awaits the operator ([ADR-0360](0360-a-rebase-settles-a-work-item-file-one-side-changes-only-by-flai-s-move-notes-a.md) §3). The move back to review does not resolve it.
- So the rule refuses the move to review while it is open, and §3 blocks the story as awaiting the operator on it.
- The story stays in progress until the operator resolves the thread. ADR-0360 left it open in review, where it held the next acceptance.

## Consequences

- S-1029's circle cannot form. A send-back's thread is resolved by the move that ends it.
- No story reaches review with a thread open on it. Review and the validating lane hold no thread for a story to settle.
- The operator sees a waiting story in progress, with its thread named, rather than in review.
- The orchestrator no longer resolves its own finding. It checks the new head and opens a new thread when the finding stands.
- A thread file that cannot be read stops the move until it is fixed.
- A story whose agent runs can be blocked. Its starts go on, since flai serve's own block stops none of them.
- Each send-back's text changes to say that the move back to review resolves it.
- Older flai releases read the widened rule under the same name, so the boards stay readable to them.

## Alternatives considered

- **A new rule, `no-open-thread`, beside `no-open-question`.** An older flai refuses to open a project whose board names it (I-0518), so it could not go on this repository's board.
- **Exempt flai's send-backs from the rule and keep their resolve on re-entry.** S-1029's circle stays, since an open thread still holds the approval into the lane.
- **Let the orchestrator keep resolving its finding in review.** The rule would refuse the move back to review while the finding is open, so the story could never get there.
- **Let flai serve's awaiting block stop starts, as any block does.** Stories would lose the restarts and starts they get today, and wait without an agent.
- **A state of its own for a story awaiting the operator.** A board change that older flai could not read, and a column that would leave the in-progress limit.
- **Let the move back to review resolve a repeated send-back too.** The operator's question would be resolved before they answer it.
- **Let the agent resolve a repeated send-back once the operator replies.** The thread asks the operator whether the conflict is settled. Only their resolve says so.
