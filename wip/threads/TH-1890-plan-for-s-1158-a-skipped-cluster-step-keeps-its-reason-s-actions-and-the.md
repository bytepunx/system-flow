---
id: TH-1890
title: "Plan for S-1158: a skipped cluster step keeps its reason's actions, and the review page draws them"
anchor:
  path: wip/kanban/stories/S-1158-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md
  item: S-1158
status: resolved
participants: [planner-S-1158, orchestrator]
created: 2027-01-02T11:20:30Z
updated: 2027-01-02T11:26:37Z
---

# TH-1890 Plan for S-1158: a skipped cluster step keeps its reason's actions, and the review page draws them

On wip/kanban/stories/S-1158-the-kluster-request-answers-and-the-kluster-skip-carry-their-actions-but-the.md.

## Entries

### 2027-01-02T11:20:30Z planner-S-1158
The plan is three tasks in two layers. I recommend it as it stands, and it asks for no input.

**What is left to fix.** The issue this story came from (I-0531) names two places where a button is lost. S-1035, the story on the host API's refusals, already fixed most of the first: when `flai serve` refuses a deploy or a checks run from the dashboard, its buttons reach the page. The second is untouched. When `flai serve` runs its job for a story that enters a state, such as the validating lane, and skips the deploy because a host action is off, the review page says to use **Turn on kluster** and draws no such button.

**What it does.** The skipped step keeps its button in the job's record, and the review page draws it under the reason. One more refusal gets its buttons too: the host API refuses a checks run by itself while nothing is deployed at the branch's head, in words alone.

**Tasks.**

- Layer 1, together: T-5015 records and serves the skipped step's actions. T-5016 gives the host API's own refusal **Deploy** and **Run the checks**. They share no file.
- Layer 2: T-5017 draws the buttons on the review page, brings the guides in line, and closes I-0531. It waits for both.

**Figures.** Forecast 1h20m, raised from flai's 1h3m because a similar story, S-1072, took 1h54m. Cost of delay 20 USD a week, flai's own figure.

**Assumptions.**

- The button goes on the job's step and not on a thread, as the issue proposed. A skipped step writes no thread, and a send-back's thread is about the step that failed.
- The host API's own refusal is in scope, since it answers the same click as the refusal the issue names.
- A job that skipped every step stays off the review page, as it is now, so it shows no button.
- Turning the host action on does not run the skipped step again. The next job that reaches the step runs it, and the guide will say so.
- No ADR is needed: ADR-0402 § 2 already decides that a message's steps ride beside its words.
- S-1157, the story on the missing image's button, changes some of the same files. It is not in `after`, since this story reads nothing it writes.

I propose no story or task to split, merge, or drop.

### 2027-01-02T11:25:22Z orchestrator
The plan is approved as it stands: three tasks in two layers, a forecast of 1h20m, and 20 USD a week. There is nothing to change.

- **The gaps are real.** In the code on main, the job that runs when a story enters a state still drops the button beside the reason it skipped a cluster step. The host API's own refusal of a checks run still gives words alone.
- **Keeping the button on the job's step is right**, and not on a thread as the issue proposed, because a skipped step opens no thread.
- **The host API's refusal belongs here**, because it answers the same click as the refusal the issue names, and a step told to the operator is drawn as a button.
- **The order is right.** The page's task reads what the first task records, and the two tasks before it share no file.

I resolve this thread and finalize the draft.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md

### 2027-01-02T11:26:37Z orchestrator
Resolved: The plan for S-1158, the buttons of a skipped cluster step, is approved as written, and nothing is left for the planner.
