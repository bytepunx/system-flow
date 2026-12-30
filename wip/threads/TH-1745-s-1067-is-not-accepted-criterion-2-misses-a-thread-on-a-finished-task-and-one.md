---
id: TH-1745
title: "S-1067 is not accepted: criterion 2 misses a thread on a finished task, and one question on a send-back"
anchor:
  path: wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md
  item: S-1067
status: resolved
participants: [orchestrator, alex]
created: 2026-12-30T03:43:07Z
updated: 2026-12-30T03:54:09Z
---

# TH-1745 S-1067 is not accepted: criterion 2 misses a thread on a finished task, and one question on a send-back

On wip/kanban/stories/S-1067-a-story-reaches-review-with-no-thread-open-on-it-shows-as-awaiting-the-operator.md.

## Entries

### 2026-12-30T03:43:07Z orchestrator
**Recommended:** reply "fix 1 and 2", which sends S-1067 back to its agent. Criterion 2 is not met. The other five criteria are met, and the close-out passed at the branch's head, `a7bdc75`. Both points come from reading the code. Neither was reproduced.

## 1. A thread on a finished task holds the story, and nothing shows it (criterion 2)

- **What happens:** a task has a thread that awaits the operator, and the task moves to `done`. The move to review then refuses, saying the thread awaits the operator. The card, the story's page, `flai board`, and `inbox` do not show the story as awaiting them.
- **Why:** the move's rule counts every unresolved thread on the story's tasks (`Unresolved`, `flai/internal/threads/threads.go`). The block uses `awaitsOperator` (`flai/internal/serve/remind.go`), which leaves out a thread whose own item is closed.
- **What it breaks:** ADR-0410 §3 says the block covers any thread on one of the story's tasks.

What the agent is to change:

- In `awaitingOn` (`flai/internal/serve/agents_launch.go`), count a thread on a finished task while its story is in progress. The reminders can keep their own rule.
- Test the block with an awaiting thread on an open task and on a done one. No test of the block has a thread on a task today.
- Test the block's failure paths, as `code-quality.md` asks: threads that cannot be read at a look and at a run's end, and a block that cannot be saved. No test looks for these warnings today.

## 2. A question asked on a send-back thread can be resolved unanswered (your decision)

- **What happens:** the agent asks you something on flai's send-back thread, and the story is blocked as awaiting you. If the agent then moves the story to review, the move passes and resolves the thread, with your answer never given.
- **Why:** `ResolvesAtReview` (`flai/internal/sendback/sendback.go`) does not look at who wrote last.
- **Why you are asked:** ADR-0410 §2 says the move resolves each send-back, so the code follows it. The story's goal says a story whose question waits on the operator stays in progress.

**Recommended:** the move refuses while the agent's question on a send-back has no answer. The agent's note that it has fixed the branch must not count as a question, or S-1029's deadlock returns. One way is for the send-back's text to say: reply here only to ask. ADR-0410 is new on this branch, so it can change with the fix.

**Alternative:** keep ADR-0410 as it is, and reply "fix 1 only".

## Minor, in the same pass

`design/conventions/strategic-agents.md`, "Accepting a story", item 5, and its template copy still say `flai serve` resolves the send-back thread once the story is back in review, and leaves a repeat open. ADR-0410 has the move to review resolve it, and a repeat hold the story in progress. `design/system/strategic-agents.md` has the same old text, and is not in the story's touches yet.

### 2026-12-30T03:54:09Z alex
Resolved.
