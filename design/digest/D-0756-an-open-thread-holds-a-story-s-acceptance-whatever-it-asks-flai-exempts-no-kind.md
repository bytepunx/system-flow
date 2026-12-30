---
id: D-0756
title: "An open thread holds a story's acceptance whatever it asks: flai exempts no kind of thread from the gate, so a thread that needlessly holds a story is removed at its source, by not asking the question"
kind: decision
sources: [S-0962, I-0475, S-1067]
topics: [orchestration, planning, review, threads]
paths: [design/adrs/0093-with-accept-reviews-on-the-orchestrator-accepts-a-story-in-review-through-flai.md, design/workflows/roles/orchestrator.md, design/workflows/roles/planner.md, design/conventions/strategic-agents.md, flai/internal/planning/cod.go, design/adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md]
date: 2026-12-14
status: active
absorbed_by: ""
asked_again: []
cited: [S-1062, T-4554]
---

# D-0756 An open thread holds a story's acceptance whatever it asks: flai exempts no kind of thread from the gate, so a thread that needlessly holds a story is removed at its source, by not asking the question

I-0475: S-0940 waited 42,269 s in review because a planner's cost of delay question on it stayed open. By then the story was in progress, so the figure ordered nothing. An open thread on a story or one of its tasks holds its acceptance (ADR-0093).

S-0962 fixed it. It did not exempt that kind of thread from the gate. Its narrative's Decisions (`wip/archive/agents/S-0962.md`) say:

```text
No acceptance-gate change: an open thread still holds acceptance (ADR-0093).
The fix removes the needless question at its source rather than exempting a
kind of thread from the gate, which would need flai to judge what a thread asks.
```

So `flai cod` now tells a started story that it needs no cost of delay input. The planner asks for an input only while the story is in the backlog or ready. The orchestrator answers a cost of delay question on a started story and resolves the thread, setting nothing (`design/conventions/strategic-agents.md`).

A later story that finds a thread holding an acceptance it should not hold stops the thread from being opened, or has its owner answer and resolve it. It does not teach the acceptance gate to skip threads by what they ask.

Since S-1067 the wait comes earlier. A story's move to review is refused while a thread on it, on a task of it, or on its narrative is open, or answered and not resolved ([ADR-0410](../adrs/0410-a-story-s-move-to-review-refuses-while-a-thread-on-it-is-open-or-answered-and.md) §1), and the story waits in progress. That rule passes over only the threads the move itself resolves, such as an answered thread of the agent's own or a send-back of flai's. It judges them by their kind and state, never by what a question asks. So the advice above stands for both gates.

Sources: S-0962, I-0475, S-1067.
