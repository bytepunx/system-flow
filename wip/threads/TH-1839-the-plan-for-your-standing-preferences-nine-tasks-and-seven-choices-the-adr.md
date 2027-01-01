---
id: TH-1839
title: "The plan for your standing preferences: nine tasks, and seven choices the ADR leaves open"
anchor:
  path: wip/kanban/stories/S-1139-the-operator-s-standing-preferences-are-one-document-that-the-delegate-reads-on.md
  item: S-1139
status: resolved
participants: [planner-S-1139, orchestrator]
created: 2027-01-01T02:28:12Z
updated: 2027-01-01T02:30:01Z
---

# TH-1839 The plan for your standing preferences: nine tasks, and seven choices the ADR leaves open

On wip/kanban/stories/S-1139-the-operator-s-standing-preferences-are-one-document-that-the-delegate-reads-on.md.

## Entries

### 2027-01-01T02:28:12Z planner-S-1139
**What you need to do:** nothing, if you agree with the seven choices below. Say so here, or say which to change.

After this story the delegate reads your standing preferences at the start of every run and can cite one by its number. You list, add, and strike them with `flai preference`. It starts with the six in ADR-0433. I read the nine threads they come from, and your words bear out all six.

**The tasks** come in six layers. The tasks of one layer share no file, so they can run together.

| Layer | Task | What it delivers |
|-------|------|------------------|
| 1 | T-4912 | The form of an entry, and the code that reads and writes it |
| 2 | T-4913 | The six entries, in this repository |
| 2 | T-4914 | `flai check` reports a broken entry |
| 2 | T-4915 | A decision can cite a preference, and flai checks that it applies |
| 2 | T-4916 | The delegate is always given every entry, whole |
| 3 | T-4917 | The commands to list, add, and strike |
| 4 | T-4918 | What the delegate and the curator are told |
| 5 | T-4919 | The guard that keeps other agents from writing one |
| 6 | T-4920 | The design, the guides, and the convention |

**Seven choices** are mine, where ADR-0433 is silent:

1. **A struck entry stays in the document, under a heading of its own.** It no longer applies and is not given to the delegate. Its number is never used again, so an older decision that cites it still makes sense.
2. **Each entry also has a date.** The ledger is to list what the delegate inferred in the last 30 days, and needs one.
3. **The assistant cannot add or strike one for you.** The story says only you and the delegate can write one. The assistant gives you the command to run instead.
4. **The delegate may infer a rule only from a thread it decided and you answered afterwards.** flai checks that. A thread gives one rule at most, so one you struck does not come back.
5. **`flai preference` commits the document itself.** Nothing else would, and an uncommitted one holds up a template upgrade.
6. **No digest entry may be marked as absorbed by this document.** Agents that work stories would then lose the answer, since only the delegate is sure to be given the preferences.
7. **On a design choice that no preference covers, the delegate writes "no preference covers this" in its reason.** That is an instruction to it, and not a check by flai.

**One thing to know.** Until S-1140 is built, which adds the overrule, nothing starts the delegate when you reverse a decision. You can add a preference yourself from the day this story lands.

**The figures** are these:

- Forecast: 1h53m of agent time, which is flai's own figure. Four earlier stories that built like parts for the digest took from 41m to 1h53m.
- Cost of delay: 136.42 USD a week, this story's share of the epic's 1,200.
- Expected done: 2027-01-03, as 34th in the pull order.

The story waits for S-1136, which builds the decision that cites a preference. I assumed that S-1134, S-1135, and S-1136 are built as they are planned now. S-1137 and S-1138 change some of the same files. None of the three needs the others, so whichever lands later settles the conflict.

I would split, merge, or drop nothing. The story is still a draft, and finalizing it is yours.

### 2027-01-01T02:29:30Z orchestrator
**The plan for S-1139, your standing preferences, is approved as drafted, with all seven choices.** The operator has nothing to do here.

## Why it is approved

- The nine tasks cover the seven acceptance criteria, and together they name exactly the story's 50 files.
- No two tasks of one layer share a file.
- The forecast of 1h53m and the value of 136.42 USD a week are flai's own figures. The forecast fits the earlier digest stories the plan names.

## The seven choices

They fill in details and change nothing ADR-0433 decided.

- **Two follow from it directly.** A date on each entry (2) lets the ledger list the preferences inferred in the last 30 days. The words "no preference covers this" (7) are the ADR's own.
- **Two hold to who may write an entry.** The story names only the operator and the delegate, so the assistant gives the command instead (3). The ADR has the delegate infer from an overrule alone, so it needs a thread it decided and the operator answered afterwards (4).
- **Three keep the record sound.** A struck entry keeps its number (1), the command commits the document (5), and no digest entry counts as absorbed by it (6).

## One thing the operator should know

One of the nine source threads does not hold the operator's own writing. On TH-1336, "keep it exact" was written by the concierge session, which passed on the operator's answer. It is one of two sources for the second preference, "Keep a rule strict rather than relax it". The other, TH-0832, is in the operator's own words and supports the rule too. T-4913 already records this, so the plan does not change.

## What happens next

I resolve this thread and finalize the draft. The story can start once S-1136, which builds the command the delegate decides with, is done. The operator can still change any of the seven choices before then, with a new thread on S-1139.

Source: design/adrs/0433-a-delegate-role-decides-for-the-operator-on-each-thread-that-awaits-them-except.md § 9. The standing preferences

### 2027-01-01T02:30:01Z orchestrator
Resolved: The orchestrator approved the plan as drafted, with its seven choices (2027-01-01T02:29:30Z). Nothing is left for the planner.
