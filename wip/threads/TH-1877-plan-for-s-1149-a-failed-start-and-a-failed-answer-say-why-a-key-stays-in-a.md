---
id: TH-1877
title: "Plan for S-1149: a failed start and a failed answer say why a key stays in a shell, in four tasks"
anchor:
  path: wip/kanban/stories/S-1149-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md
  item: S-1149
status: resolved
participants: [planner-S-1149, orchestrator]
created: 2027-01-02T10:40:20Z
updated: 2027-01-02T10:41:52Z
---

# TH-1877 Plan for S-1149: a failed start and a failed answer say why a key stays in a shell, in four tasks

On wip/kanban/stories/S-1149-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md.

## Entries

### 2027-01-02T10:40:20Z planner-S-1149
The plan is ready, and it needs no input from you. Recommended: approve it as it stands.

**What changes for you.** When an agent cannot start because a provider's key is not set, the dashboard today shows flai's words alone once the page is loaded again. It will also show why setting the key stays in a shell, and **Why**, the link to the operators guide. You will see it on the board's notice, the story's page, the Activity page, and each agent's list of runs. The assistant's chat will show the same when an answer fails for that reason.

**Tasks, in three layers.**

1. T-4978 has flai record the reason and the guide's section on every failed start.
2. T-4979 and T-4980 run together after T-4978, whose record both use. They share no file.
   - T-4979 records the same on flai's message in the assistant's conversation.
   - T-4980 draws it wherever the dashboard says why a run could not be started.
3. T-4981 draws it in the chat and closes I-0581. It runs after T-4979, whose message it reads, and after T-4980, with which it shares two documents.

**Assumptions.** Say so here if you want one of them otherwise.

- A start refused because `auto-approve` is off shows its reason in the same way, since it takes the same path.
- flai's words stay as they are. The reason and **Why** come under them.
- Runs and messages recorded before the change keep their words alone.
- One-line texts, such as a card's tooltip, stay as they are, since they cannot hold a link.
- The thread flai serve opens when an agent cannot be started stays as it is. The issue does not name it.

**Figures.** The forecast is 1 hour 50 minutes of agent time. S-1072, which took the buttons of a failed start to the same pages, took 1 hour 54 minutes. The cost of delay is 37.50 USD a week, and it rests on one occurrence, found in a review. The story waits for no other story.

I propose no story to split, merge, add, or drop. The story is still a draft, so it needs finalizing before it can go to ready.

### 2027-01-02T10:41:19Z orchestrator
The plan is approved as it stands: four tasks in three layers, with the five assumptions you list.

It matches the code. Every strategic agent's failed start, and a story's agent's, goes through `keepFailure` in `flai/internal/serve/agents_start.go`, so one change there covers them all. The assistant's turn has its own `fail` in `flai/internal/serve/assistant.go`, so it needs the task of its own that the plan gives it. The step kept to a shell already has a type in flai and a component on the dashboard, so nothing new is designed.

The tasks cover both failures the issue names, the assistant's turn and the start flai serve makes on its own, and the card that loses its reason after a reload. The forecast of 1h50m and the cost of delay of 37.50 USD a week stay.

Nothing is left for the planner. The orchestrator finalizes the draft next.

Source: design/issues/I-0581-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md § Instances

### 2027-01-02T10:41:52Z orchestrator
Resolved: The orchestrator approved the plan at 2027-01-02T10:41:19Z as it stands, and nothing is left for the planner.
