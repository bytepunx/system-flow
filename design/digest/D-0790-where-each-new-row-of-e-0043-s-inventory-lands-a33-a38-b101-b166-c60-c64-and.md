---
id: D-0790
title: "Where each new row of E-0043's inventory lands (A33–A38, B101–B166, C60–C64, and A19, B76): Recommended: all as recommended, with two points added"
kind: answer
sources: [TH-1620, S-1058]
topics: [dashboard, cli, flai, go, flaiover, sveltekit, code, all]
paths: [design/system/flaiover-dashboard.md, docs/operators/index.md, design/issues/I-0524-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md, design/issues/summary.md]
date: 2026-12-24
status: absorbed
absorbed_by: "design/system/flaiover-dashboard.md#actions-a-message-carries-e-0043"
asked_again: []
cited: [S-1034]
---

# D-0790 Where each new row of E-0043's inventory lands (A33–A38, B101–B166, C60–C64, and A19, B76): Recommended: all as recommended, with two points added

The operator, alex, answered TH-1620 at 2026-12-24T16:22:45Z.

What was asked:

```text
The sweep is done. It added 77 rows to `design/system/flaiover-dashboard.md` § Actions a message carries (E-0043), on `story/S-1058`. Each row's Place column holds my proposal, grouped the way TH-1582 grouped them (D-0786). Answer **all as recommended**, or name the group numbers you want changed and how.
```

The answer:

```text
**Recommended: all as recommended, with two points added.**

**Why the grouping holds.**
- It follows the grouping you confirmed on TH-1582 (D-0786). A step the host API already takes is a button in the story whose area it is. A step with no method goes to the new-method story that adds one. Every story it names is still in the backlog or ready, so each can still be widened: S-1034–S-1038 are ready, and S-1040–S-1043, S-1045, and S-1056 are in the backlog.
- Group 4 keeps in a shell only steps that ADR-0402 § 4 lists, or that a document gives a reason for: ADR-0029, ADR-0369, ADR-0070, ADR-0289, ADR-0221, ADR-0039, and installing Docker, `kluster`, and `kubectl`. The autostart step in B152 is starting flai when no flai is connected, so ADR-0029 covers it.
- Every gap in group 5 names an open issue: I-0484, I-0487, I-0489, and I-0490. Filing the four new issues in group 6 is what ADR-0385 § 5 asks for.
- Group 7: A19's reader is the operator, so "words kept: the agent's own step" does not fit it. Its step is `test.run`, which the host API takes, so it is a button in S-1034. B76 belongs in S-1035, because `settings.serve` takes the step.

**1. Name the step in a row that sits in more than one group.** The thread lists these rows in two or three groups without saying which step goes where: B124, B126, B127, B131, B144, B146, B150, B152, B157, B166, and C62. Their Place cells should name each step and its place, as B136, B142, B143, B148, and B160 already do. Otherwise the planner's revisit cannot tell which part widens which story.

**2. B123's `docker start` needs root, not an install.** Starting the Docker daemon is not installing it. Give its shell-list row the reason "a step that needs root" (ADR-0402 § 4). Otherwise give it a gap under an issue. Do not file it under ADR-0259 § 7 or ADR-0010.

**What follows on confirmation.** S-1058's agent writes the settled Places into the table. It adds the shell-list rows to `docs/operators/index.md`, records the four new issues under T-4504, and closes I-0524. Then the planner's revisit of E-0043 widens S-1034, S-1035, S-1036, S-1037, S-1038, S-1056, and the new-method stories.

Source: design/adrs/0402-a-step-the-operator-is-told-to-take-is-an-action-the-dashboard-draws-as-a.md § 4. A button whose host action is off
```

Source: TH-1620.
