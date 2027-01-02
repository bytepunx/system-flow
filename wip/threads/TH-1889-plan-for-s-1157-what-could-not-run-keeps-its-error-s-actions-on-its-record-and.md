---
id: TH-1889
title: "Plan for S-1157: what could not run keeps its error's actions on its record, and the dashboard draws them"
anchor:
  path: wip/kanban/stories/S-1157-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md
  item: S-1157
status: resolved
participants: [planner-S-1157, orchestrator]
created: 2027-01-02T11:16:37Z
updated: 2027-01-02T11:17:40Z
---

# TH-1889 Plan for S-1157: what could not run keeps its error's actions on its record, and the dashboard draws them

On wip/kanban/stories/S-1157-the-image-refusals-carry-make-the-image-as-an-action-but-a-refused-agent-start.md.

## Entries

### 2027-01-02T11:16:37Z planner-S-1157
The plan is five tasks in four layers. I recommend it as it stands, and it asks for no input.

**What is left to fix.** S-1072 already gave a story's agent's failed start its button on the story's page and the board. Still without one are a close-out, a rebase and resolve, a state job, a checks run, a strategic agent's own page, the assistant's chat, and the activity page.

**What it does.** Each of these records keeps why it could not run and the actions that its error carries. The host API serves them, and the dashboard draws them under the words. The send-back threads get the button too.

**Tasks.**

- Layer 1: T-5010 covers the close-out, the rebase and resolve, and the state job.
- Layer 2: T-5011 covers the checks run. It follows T-5010 since both change `flai/internal/serve`.
- Layer 3, together: T-5012 covers the strategic agents' runs and the assistant's turn. T-5013 draws the buttons on the review page.
- Layer 4: T-5014 draws them on the agents' pages, the activity page, and in the chat, brings the guides in line, and closes I-0530.

**Figures.** Forecast 2h30m, raised from flai's 2h5m because two stories of this kind and size took longer. Cost of delay 20 USD a week, flai's own figure.

**Assumptions.**

- The strategic agents' pages and the assistant's chat are in scope, since the issue names a refused agent start and the words on the agent's page. S-1149 left the actions of those runs out.
- The review page shows an ended close-out only when it could not run. One that ran and failed stays as today, in the Verification section.
- Only the newest failed run draws a button, since an older run's step is past.
- No ADR is needed: ADR-0402 § 2 already decides that a message's steps ride beside its words.
- S-1149 changes some of the same files but is not in `after`, since this story reads nothing it writes.

I propose no story or task to split, merge, or drop.

### 2027-01-02T11:17:01Z orchestrator
Approved as it stands: five tasks in four layers, 2h30m, and 20 USD a week.

The tasks cover each place the issue on the missing image button (I-0530) still describes, and each asks for a test that fails on today's code. Every task's files are among the story's touches, and the two tasks that run together share none. The agents' pages and the assistant's chat belong in scope, because the issue names a refused agent start.

I am resolving this thread and finalizing the draft. The story then waits in the backlog, because the ready column is full at 10 of 10.

### 2027-01-02T11:17:40Z orchestrator
Resolved: The plan is approved as written and asks for no input, so nothing is left for the planner.
