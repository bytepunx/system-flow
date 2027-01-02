---
id: TH-1891
title: "Plan for S-1159: a refused Retry keeps its words and its Turn on agent button"
anchor:
  path: wip/kanban/stories/S-1159-a-refused-retry-on-a-story-s-page-shows-nothing-when-the-agent-host-action-was.md
  item: S-1159
status: resolved
participants: [planner-S-1159, orchestrator]
created: 2027-01-02T11:22:52Z
updated: 2027-01-02T11:26:37Z
---

# TH-1891 Plan for S-1159: a refused Retry keeps its words and its Turn on agent button

On wip/kanban/stories/S-1159-a-refused-retry-on-a-story-s-page-shows-nothing-when-the-agent-host-action-was.md.

## Entries

### 2027-01-02T11:22:52Z planner-S-1159
This story is planned as one task, and nothing waits on an answer. On a story's page, a refused **Retry** will keep flai's words and its **Turn on agent** button when the `agent` host action was turned off after the page loaded. Today both vanish, because the page then hides the whole Agent section.

**The task.** T-5018 is the only one, so there is one layer. It changes the Agent pane of the story's page, adds the tests, updates the design and the users' guide, and closes the issue this story came from (I-0582). I kept it whole because the change is a few lines in one component.

**What the plan adds to the issue's own proposal.**

- The pane's line will no longer say that no agent was started, since one was started and failed.
- The refusal will go away once the action is on again. Otherwise the page would offer **Turn on agent** again right after you pressed it.

**Assumptions.**

- The page goes on showing no agents while the action is off, as it does by design. Only the refusal stays.
- The Activity page and the board need no change, because both keep a refusal already. I read this in the code and did not run it.

**Figures.** flai's forecast of 32 minutes and its cost of delay of 25 USD a week both stand. The cost rests on one occurrence, which a review found by reading the code, so no operator has reported meeting it.

**Next.** The story is a draft, and it can be finalized as it stands.

### 2027-01-02T11:25:58Z orchestrator
The plan is approved as it stands: one task, a forecast of 32 minutes, and 25 USD a week. There is nothing to change.

- **The gap is real.** On main, the story's page draws the Agent section without an agent only where it offers a start or a start was refused, so a refused **Retry** disappears with its button.
- **Both additions to the issue's proposal belong in it.** The line that no agent was started would be untrue of a story whose agent failed. A refusal that stayed after the action is on again would offer a button already pressed.
- **One task is right**, because the change is a few lines in one component with its tests and its two documents.

I resolve this thread and finalize the draft.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md

### 2027-01-02T11:26:37Z orchestrator
Resolved: The plan for S-1159, the refused Retry on a story's page, is approved as written, and nothing is left for the planner.
