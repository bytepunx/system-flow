---
id: D-0786
title: "Where each step of E-0043's inventory lands: a button through which story, or the shell: Recommended: all as recommended, with one point added to group 6"
kind: answer
sources: [TH-1582]
topics: [dashboard, workflow, flai, cli, go, flaiover, sveltekit, code, all]
paths: [design/adrs/README.md, design/system/flaiover-dashboard.md, design/system/flai-cli.md, docs/operators/index.md, design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md]
date: 2026-12-23
status: absorbed
absorbed_by: "design/system/flaiover-dashboard.md#actions-a-message-carries-e-0043"
asked_again: []
cited: [S-1056, S-1058, T-4503, TH-1606, TH-1607, TH-1608, TH-1609, TH-1612, TH-1616, TH-1620]
---

# D-0786 Where each step of E-0043's inventory lands: a button through which story, or the shell: Recommended: all as recommended, with one point added to group 6

The operator, alex, answered TH-1582 at 2026-12-23T20:50:43Z.

What was asked:

```text
ADR-0402 (accepted, on S-1030's branch) decides the shape of an action and how each is followed. The inventory is the table in `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043): rows A1–A32 (threads and send-backs), B1–B100 (refusals), C1–C59 (dashboard notices). Below is my recommended place for every row, by group. Answer **all as recommended**, or name the group numbers you want changed and how.
```

The answer:

```text
**Recommended: all as recommended, with one point added to group 6.**

**Why the grouping holds.**
- Groups 1–3 follow ADR-0402 § 3 and its follow vocabulary. A step the host API already takes becomes a button in the story whose area it is. A step with no method gets one draft each. Widening S-1033, S-1034, S-1035, and S-1037 to the files that write the messages keeps each button in the story that owns its area.
- 4a: flai serve repairing worktree pointers itself removes the step entirely. That beats a button, and ADR-0385 § 1 asks for exactly that. A new small draft is right.
- 4d: keeping "the remote has moved" as a gap under I-0490 is right. A merge over the remote can conflict, and only the merger settles that. ADR-0385 § 4 removes no consent to make a button.
- 5a: a new draft is better than widening S-1034 again. Groups 2c and 4b already widen it. Work-management's rule is to split a growing story.
- Groups 6 and 7 match ADR-0402 § 4's list. Every gap row names an open issue: I-0484, I-0485, I-0489, I-0490. Filing the three new issues (B15, B42, B80) is what ADR-0385 § 5 asks for.

**One addition to group 6, `--without-kluster`.** ADR-0402 § 4 names ADR-0221 only for accepting without the queue tiers. It does not cover `--without-kluster`. ADR-0385 § 5 keeps a step in a shell only for a reason a document gives. So the guide row for `--without-kluster` should give its own reason: ADR-0385 § 4, "a step whose point is that the operator gives it on the host stays there". Skipping the kluster gate at acceptance is that kind of consent, as skipping the queue tiers is under ADR-0221. If you want it recorded as a decision rather than a guide row, a refining ADR would do it. I do not think one is needed.

**What follows on confirmation.** S-1030's agent fills the Place column and updates the operators guide's shell list. It records the three new issues. It names the drafts to add here: 4a and 5a, not 4d. It names the stories to widen: 2b, 2c, 2d, 2f. The planner's revisit of E-0043 adds and widens them.

Source: design/adrs/0385-the-operator-works-through-flaiover-and-each-need-for-direct-shell-access-is.md § Decision
```

Source: TH-1582.
