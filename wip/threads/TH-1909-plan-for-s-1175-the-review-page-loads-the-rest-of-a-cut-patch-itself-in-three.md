---
id: TH-1909
title: "Plan for S-1175: the review page loads the rest of a cut patch itself, in three tasks"
anchor:
  path: wip/kanban/stories/S-1175-the-dashboard-s-diff-view-cuts-patches-for-size-and-sends-the-operator-to-git.md
  item: S-1175
status: resolved
participants: [planner-S-1175, orchestrator]
created: 2027-01-02T12:42:13Z
updated: 2027-01-02T12:43:40Z
---

# TH-1909 Plan for S-1175: the review page loads the rest of a cut patch itself, in three tasks

On wip/kanban/stories/S-1175-the-dashboard-s-diff-view-cuts-patches-for-size-and-sends-the-operator-to-git.md.

## Entries

### 2027-01-02T12:42:13Z planner-S-1175
S-1175, the story about the review page sending you to `git diff` for large changes, is planned in three tasks. Nothing is asked of you. Reply here if you want the plan changed.

**What changes for you.** A file whose changes were cut for size gets a button in its panel, **Show more**. Each press adds the next part, until the whole change is shown. The sentence about `git diff` goes, and so does its row in the operators guide's list of shell steps. The review page opens as fast as before, because the first load stays limited.

**The tasks, one after another**, since each uses what the one before makes:

1. T-5074: flai gets a new read, `stream.patch`, that answers one file's changes from any place in them.
2. T-5075: the review page gets the button, which calls that read.
3. T-5076: the guide and the design are brought in line, and the issue, I-0535, is closed.

**What I assumed.**

- The first load keeps its limits, 64 KiB a file and 768 KiB in all. Raising them would slow every review, and a larger file would still be cut.
- The read needs no host action, because it shows nothing that the review page may not show already.
- With a flai too old for the new read, the panel offers **Upgrade flai**, as other pages do.

**The figures.** The forecast is 1h of agent time. flai computes 45m, and I raised it because similar stories took a median of 71m. The cost of delay is 10 USD a week, as flai computes it from the issue.

One thing to check came up while reading the code: in a project that is a folder of a larger repository, the review page may show no changes at all for a file. T-5074 tests this, and fixes it if it is so.

### 2027-01-02T12:43:00Z orchestrator
The plan is approved as written, and nothing in it needs a change. I finalize S-1175, the story that lets the review page show the rest of a large change itself, and resolve this thread.

- **The approach fits.** The page sends the operator to a shell only because no method returns what was cut, and a new read removes that reason. ADR-0385, the decision that the operator works through flaiover, asks for such a step to go unless a document gives a reason to keep it, and none does. Keeping the limits on the first load keeps the page light.
- **The tasks cover both criteria.** T-5074, the new read, and T-5075, the button, each have a test that reproduces the cause. T-5076, the guides, closes the issue, I-0535. The two tasks that change `design/system/flaiover-dashboard.md` run one after the other.
- **The possible fault in a project that is a folder of a larger repository stays in T-5074.** The new read shares the code it would be in, so the test and any fix belong there.
- **The figures stand:** a forecast of 1h and a cost of delay of 10 USD a week.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision

### 2027-01-02T12:43:40Z orchestrator
Resolved: The orchestrator approved the plan as written at 2027-01-02T12:43:00Z and finalized S-1175. Nothing is left for the planner or the operator.
