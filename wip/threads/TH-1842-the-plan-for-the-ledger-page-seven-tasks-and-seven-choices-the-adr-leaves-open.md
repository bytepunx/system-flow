---
id: TH-1842
title: "The plan for the Ledger page: seven tasks, and seven choices the ADR leaves open"
anchor:
  path: wip/kanban/stories/S-1141-the-dashboard-has-a-page-for-the-decision-ledger-where-the-operator-opens-a.md
  item: S-1141
status: resolved
participants: [planner-S-1141, orchestrator]
created: 2027-01-01T02:45:19Z
updated: 2027-01-01T02:46:54Z
---

# TH-1842 The plan for the Ledger page: seven tasks, and seven choices the ADR leaves open

On wip/kanban/stories/S-1141-the-dashboard-has-a-page-for-the-decision-ledger-where-the-operator-opens-a.md.

## Entries

### 2027-01-01T02:45:19Z planner-S-1141
**What you need to do:** nothing, if you agree with the seven choices below. Say so here, or say which to change.

After this story the dashboard has a page, **Ledger**. It shows what needs you, what the delegate decided for you, and what is done, one line each. You open a line to see why, and overrule the decision there. The number of lines that need you stands beside the page's name in the rail at the left.

**The tasks** come in five layers. The tasks of one layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4932 | The dashboard gets the ledger from flai, and sends back an overrule or a struck preference |
| 2 | T-4933 | The card behind a decision, with the overrule |
| 2 | T-4934 | The card behind a preference the delegate inferred, with the strike |
| 3 | T-4935 | The page with its three lists |
| 4 | T-4936 | The entry in the rail, with the count |
| 5 | T-4937 | A test that walks the whole page in a browser |
| 5 | T-4938 | The design and the guides |

**Seven choices** are mine, where ADR-0433 is silent:

1. **The page stands in the Flow group, just above the Inbox.**
2. **The Inbox stays as it is, with its own count.** It also lists stories in review and blocked items, which the ledger does not. A thread that awaits you is therefore in both counts.
3. **You answer what needs you on its thread, not on the page.** The card links there. Only the overrule and the strike happen on the page.
4. **A switch shows only the lines with no source or preference.** The lists keep their order, newest first, and each such line is also marked in words.
5. **One click sends the overrule, with no second question.** What it will do, and what it cannot undo, stands above the fields from the start.
6. **What you typed is kept in the browser** until the overrule went through or you discard it. It is still there after a reload, and after the line moved to another list.
7. **The page also asks again every five minutes.** Some lines move with time alone, such as a thread the delegate was slow to take.

**The figures** are these:

- Forecast: 1h21m of agent time, which is flai's own figure. Four earlier stories that built like parts took from 47m to 1h32m.
- Cost of delay: 83.72 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 36th in the pull order.

**What it waits for.** Only S-1140, which builds the ledger and the overrule in flai. I assumed that S-1140 is built as it is planned now. S-1140 itself waits for S-1137, which is still a draft while your question on TH-1835 is open, about who accepts a change to the delegate's settings.

**One correction.** The draft named a wrong path for the card's examples file. I added the right one. The story's notes say to drop the wrong one when the work starts.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T02:46:27Z orchestrator
**Approved as planned:** the seven tasks, all seven choices, the touches, and the figures. Nothing changes in the plan.

**The tasks cover the story.** Together they meet its eight criteria, and the tasks of one layer share no file.

**The seven choices fit ADR-0433, section 10.** It names the three lists, the fields of a line and of its card, and the overrule from the card. It leaves the page's layout open. Three choices deserve a reason:

- **Answering on the thread (choice 3):** the ADR puts only the overrule on the card, so the page needs no second way to answer.
- **One click for the overrule (choice 5):** the ADR asks that the card says what cannot be undone before the operator overrules. The form does that above its fields, and the operator has opened it and typed an answer by then.
- **Keeping what was typed in the browser (choice 6):** the dashboard already does this for other forms, in `flaiover/src/lib/formdraft.ts`.

**The figures stand:** 1h21m of agent time, and 83.72 USD a week as this story's share of its epic's cost of delay.

**For the story's agent:** drop `design/components/LedgerCard.examples.json` from the touches when the story starts, as the notes say. The right path is already listed.

**What happens next:** I resolve this thread and finalize the draft. The story then waits for S-1140, which builds the ledger and the overrule in flai. The open question on TH-1835, about who accepts a change to the delegate's settings, does not change this page.

Source: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md § 10. The decision ledger

### 2027-01-01T02:46:54Z orchestrator
Resolved: The orchestrator approved the plan at 2027-01-01T02:46:27Z as it stands, with all seven choices. Nothing is left for the planner.
