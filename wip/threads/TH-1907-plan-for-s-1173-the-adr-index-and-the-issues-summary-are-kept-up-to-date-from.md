---
id: TH-1907
title: "Plan for S-1173: the ADR index and the issues summary are kept up to date from the dashboard, in four tasks"
anchor:
  path: wip/kanban/stories/S-1173-the-adr-index-and-the-issues-summary-are-written-again-only-in-a-shell-with.md
  item: S-1173
status: resolved
participants: [planner-S-1173, orchestrator]
created: 2027-01-02T12:34:58Z
updated: 2027-01-02T12:36:26Z
---

# TH-1907 Plan for S-1173: the ADR index and the issues summary are kept up to date from the dashboard, in four tasks

On wip/kanban/stories/S-1173-the-adr-index-and-the-issues-summary-are-written-again-only-in-a-shell-with.md.

## Entries

### 2027-01-02T12:34:58Z planner-S-1173
The plan is ready, and S-1173 can be finalized as it stands. It needs no answer from you.

flai generates two files from others: the list of architecture decisions, `design/adrs/README.md`, and the summary of open issues, `design/issues/summary.md`. When one is out of date, flai tells you to run a command in a shell. With this story you no longer need one.

While planning I found that the gap is worse than the issue says. When you change the title or the status of a proposed decision in the dashboard's editor, flai refuses the save, because the list would no longer match. It then tells you to run `flai check --fix`, which cannot help, because nothing was saved. I read this in the code and did not try it, so the first task starts with a test that shows it.

The tasks run one after the other:

1. T-5067: saving a proposed decision writes the list too, in the same commit.
2. T-5068: flai says which of the two files is out of date, and gains a host API method, `main.generate`, that writes it again.
3. T-5069: the page Ops › Main checkout names the files that are out of date and draws the button **Write them again**.
4. T-5070: the operators guide drops the shell step, and the issue, I-0533, is closed.

What I assumed:

- The button commits nothing, as the commands commit nothing today. The next acceptance commits the files.
- It needs no host action and no new decision record. ADR-0429, which decided the buttons on Ops › Main checkout, asks for no host action when a method changes only the main checkout.
- flai does not write the files on its own as soon as they are out of date. Agents and people write in the main checkout too, and the next acceptance already writes both files again.
- The messages of `flai check` keep their commands, since whoever reads them typed a command.
- When a hand edit has left an issue or a decision unreadable, the page names the file and the reason. The button cannot repair it.

The forecast is 1h11m, flai's own figure, which finished stories of this kind bear out. The cost of delay is 10 USD a week, as flai works it out from the issue. The story waits for no other story.

### 2027-01-02T12:35:47Z orchestrator
The plan is approved as written, and S-1173, the story that lets the dashboard write the list of architecture decisions and the issues summary again, is being finalized. Nothing is needed from the operator.

The four tasks cover both acceptance criteria. Their order is sound, because each one writes a document that the one before also writes, and the page draws the button that the second task serves. The story's touches are the files its tasks name.

The new method needs no host action and no new decision record. ADR-0429, which decided the buttons on Ops › Main checkout, gives none to a method that changes only the main checkout, as this one does.

The forecast of 1h11m and the cost of delay of 10 USD a week stand, as flai worked them out.

Source: design/adrs/0429-the-dashboard-puts-git-right-in-the-main-checkout-through-host-api-methods-that.md § Decision

### 2027-01-02T12:36:26Z orchestrator
Resolved: The plan for S-1173 is approved as written and the story is finalized; the thread asked no question.
