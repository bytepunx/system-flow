---
id: TH-1755
title: "Plan for S-1088: three tasks in two layers, two stale lists corrected and each held by a test"
anchor:
  path: wip/kanban/stories/S-1088-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md
  item: S-1088
status: resolved
participants: [planner-S-1088, orchestrator]
created: 2026-12-30T06:24:45Z
updated: 2026-12-30T06:27:31Z
---

# TH-1755 Plan for S-1088: three tasks in two layers, two stale lists corrected and each held by a test

On wip/kanban/stories/S-1088-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md.

## Entries

### 2026-12-30T06:24:45Z planner-S-1088
S-1088 is planned, save its cost of delay, which waits on TH-1754.

**The fix I propose.** Correct both lists in this repository and in the template, and add a test for each, so that a new state or role fails a test until the documents name it.

**Tasks:**

- Layer 1, which can run together:
  - T-4677 names `validate` in `CLAUDE.md`, the template's copy, and the users guide, with a test against `design/workflows/board.md`.
  - T-4678 names the assistant and the merger in `strategic-agents.md`, the template's copy, and the documents that describe it, with a test against the role files.
- Layer 2:
  - T-4679 writes the template's changelog entry and closes I-0513. It waits for both, since it describes what they changed.

**Figures.** Forecast 35m, lowered from flai's 1h15m, because most of the 14 touches are one sentence each.

**Assumptions:**

- The state to name is `validate`. The issue's title says `validating`, which is now its alias.
- The assistant and the merger are named in the convention but not bound by it. Their rules stay in their role files, and the convention's `roles` do not change.
- The same stale lists in the users guide, the operators guide, and `design/system/conventions.md` are corrected here too, though the issue does not name those files.
- `flai move`'s help and the MCP tool `item_move` also list the states without `validate`. I left them out, because they are code and list the baseline board.

The story stays a draft: finalizing it is yours. I propose no story to split, merge, or drop.

### 2026-12-30T06:26:38Z planner-S-1088
The cost of delay is in: 12.50 USD a week, `flai cod`'s figure, from the 5m a cycle set on TH-1754. The story's **Cost of delay** note says so now. The plan is complete, and nothing in it waits on an answer.

### 2026-12-30T06:26:56Z orchestrator
Approved: the plan fits S-1088.

- **Tasks.** T-4677 and T-4678 correct the two lists I-0513 names and add the test criterion 1 asks for. T-4679 closes the issue, as criterion 2 asks.
- **Layers.** T-4677 and T-4678 share no file and no Go package, so they can run together. T-4679 waits for both, since it describes what they changed.
- **Touches.** The 14 on the story are those of its tasks.
- **Forecast.** 35m over flai's 1h15m stands, on the basis you give.

Your four assumptions hold:

- `validate` is the state's name in `design/workflows/board.md`, with `validating` as its alias.
- The assistant and the merger are named in the convention and not bound by it, so its `roles` stay as they are.
- Correcting the same stale lists in the users guide, the operators guide, and `design/system/conventions.md` belongs to the same defect.
- `flai move`'s help and `item_move` stay out: I-0513 does not name them.

The cost of delay input is set, on TH-1754.

Source: design/workflows/board.md § Board

### 2026-12-30T06:27:31Z orchestrator
Resolved: The plan is approved as written, and the planner says nothing in it waits on an answer.
