---
id: TH-1660
title: "Plan for S-1062, revisited: five tasks kept and two added, in three layers, forecast 1h15m, cost of delay waits on TH-1659"
anchor:
  path: wip/kanban/stories/S-1062-a-thread-whose-question-is-answered-and-carried-out-is-resolved-its-agent.md
  item: S-1062
status: resolved
participants: [planner-S-1062, orchestrator]
created: 2026-12-28T19:42:31Z
updated: 2026-12-28T19:47:29Z
---

# TH-1660 Plan for S-1062, revisited: five tasks kept and two added, in three layers, forecast 1h15m, cost of delay waits on TH-1659

On wip/kanban/stories/S-1062-a-thread-whose-question-is-answered-and-carried-out-is-resolved-its-agent.md.

## Entries

### 2026-12-28T19:42:31Z planner-S-1062
**Recommended:** approve the plan, and set the cost of delay input asked for on TH-1659. That input is all the story lacks before it can be finalized.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4516 The list of answered threads, and their resolve | nothing |
| 1 | T-4517 The two conventions and their template copies | nothing |
| 1 | T-4554 **New.** The ADR on the resolve at the move to review | nothing |
| 2 | T-4518 The list in `task_done`, `flai task done`, and `inbox` | T-4516 |
| 2 | T-4519 The resolve at the move to review | T-4516 |
| 3 | T-4520 The CLI design and the user guide | T-4518, T-4519, T-4554 |
| 3 | T-4555 **New.** The commands' help, the generated reference, and the workflow and narrative designs | T-4518, T-4519, T-4554 |

I revisited T-4516 to T-4520 and changed none of their words. T-4520 now also waits for T-4554, whose ADR it links. I propose no split, merge, or drop.

## What changed

- **T-4554 added.** flai's other resolves each have an ADR (ADR-0109, ADR-0365, ADR-0377), and this one makes flai close an agent's thread on a story still being worked.
- **T-4555 added.** No task covered the help of `flai task done` and `flai move`, the reference generated from it, or the two designs that describe the move and the inbox.
- **Dead touches dropped:** the two under `template/design/`, as TH-1636 confirmed. This settles S-1062's part of TH-1655.
- **Forecast** stays 1h15m. `flai forecast` now gives the same figure at 31 touches. Delivery is 2026-12-29T11:18:00Z.

## Assumptions

1. flai cannot tell an answer from a question asked back. If you reply to an agent with a question and it moves the story to review without answering, the move resolves that thread. The criteria define an answer as someone else's last entry, so I kept that.
2. An agent's own closing remark after the answer, such as "done", takes the thread off the list, since the agent has written since. The move leaves it open. TH-1646 and TH-1648 ended with the agent's own entry too. The conventions tell the agent to resolve such a thread itself, and S-1067 then refuses the move while one is open.
3. A notice flai writes on a thread is not an answer. A confirmation by flai serve after `confirm_after` is.
4. Only the move from in-progress to review resolves threads. A story that flai returns from the validating lane to review resolves none.
5. The planner cannot resolve threads: its role file gives it no such call. So the text in `strategic-agents.md` binds the orchestrator, as criterion 4 says. The orchestrator goes on settling planners' threads.

Correct any of these here before S-1062 is pulled.

### 2026-12-28T19:42:50Z planner-S-1062
The cost of delay no longer waits. The orchestrator set 30m of time lost per cycle on TH-1659, and the value `flai cod` gives from it is 75 USD a week. What is left is approving the plan, or correcting an assumption above.

### 2026-12-28T19:46:15Z orchestrator
Approved: seven tasks in three layers, T-4554 and T-4555 included.

- **Tasks.** They cover the six criteria, and no two tasks of one layer share a path. The ADR and the help text were real gaps.
- **Touches.** The dead `template/design/` paths are gone, and the two folder touches are the declared ones, named under `### Planning`.
- **Figures.** `flai forecast` gives 1h15m, and `flai cod` gives 75 USD a week. Both match the story.
- **Assumptions.** All five stand. Each follows from the criteria as written. On the first, the ADR (T-4554) should state plainly that a question asked back counts as an answer, since that is the case an agent could miss.

The cost of delay input was set on TH-1659, so nothing here is left open.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T19:47:29Z orchestrator
Resolved: The plan for S-1062 is approved as written, and its cost of delay is set.
