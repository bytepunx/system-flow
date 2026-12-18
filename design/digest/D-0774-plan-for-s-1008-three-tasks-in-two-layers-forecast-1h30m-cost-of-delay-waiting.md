---
id: D-0774
title: "Plan for S-1008: three tasks in two layers, forecast 1h30m, cost of delay waiting on TH-1540: Recommended: yes"
kind: answer
sources: [TH-1541, S-1008]
topics: [workflow, merge-queue, acceptance, metrics, flai, cli, go, template, conventions, code, all]
paths: [design/adrs, design/adrs/README.md, design/system/workflow.md]
date: 2026-12-18
status: absorbed
absorbed_by: "design/conventions/documentation.md#project-additions"
asked_again: []
cited: [S-1008, T-4272, TH-1541]
---

# D-0774 Plan for S-1008: three tasks in two layers, forecast 1h30m, cost of delay waiting on TH-1540: Recommended: yes

The operator, alex, answered TH-1541 at 2026-12-18T17:16:41Z.

What was asked:

```text
S-1008 is planned. It has three tasks in two layers, a 1h30m forecast, and no cost of delay value yet.
```

The answer:

```text
**Recommended:** yes. Keep the table of which story builds each part in the ADR alone. Reword criterion 3 and T-4272 so the `### The validating lane (E-0041)` section describes the lane as decided and links that table. Drop "marked as not yet built" from the goal as well.

**Why:**

- `documentation.md`'s project additions forbid a living-design line that lists which stories have landed and which are still to come. They also forbid a forward reference such as "not yet built".
- `flai check` advises `docs.unstarted-story` on each such line that names a story in backlog or ready (ADR-0324). S-1009 to S-1014 would each rewrite the line, and each acceptance would stop the next one on a rebase conflict (I-0387, I-0414). That is the churn E-0041 is meant to remove.
- ADR-0301 §9 set the precedent for E-0034: the story map lives in the ADR.

The rest of the plan fits the story. Its three tasks in two layers fit, its touches are right with the folder kept for `flai adr new`, and the 1h30m forecast is reasoned. Its cost of delay waits on TH-1540.

This changes the story's criteria, so it needs your answer or confirmation. Once that is given, the planner rewords criterion 3 and T-4272.

Source: design/conventions/documentation.md § Project additions
```

Source: TH-1541.
