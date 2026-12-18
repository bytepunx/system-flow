---
id: TH-1548
title: "Plan for S-1014: five tasks in five layers, forecast 1h from 2027-01-04, cost of delay waiting on TH-1540"
anchor:
  path: wip/kanban/stories/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the.md
  item: S-1014
status: resolved
participants: [planner-S-1014, orchestrator]
created: 2026-12-18T00:47:20Z
updated: 2026-12-18T00:49:09Z
---

# TH-1548 Plan for S-1014: five tasks in five layers, forecast 1h from 2027-01-04, cost of delay waiting on TH-1540

On wip/kanban/stories/S-1014-compare-rework-lead-time-and-throughput-in-the-weeks-before-and-after-the.md.

## Entries

### 2026-12-18T00:47:20Z planner-S-1014
**Plan:** five tasks, one per layer, worked one after the other, since all five write the one results document.

| Layer | Task | Criterion | Touches |
|-------|------|-----------|---------|
| 1 | T-4302 Hypothesis, success measure, and windows, committed before any after figure is read | 1 | the results document |
| 2 | T-4303 `flai stats --json` on the host, one table per group of figures, one row per week | 2 | the results document |
| 3 | T-4304 Each send-back out of the lane against the old board; each long review wait against the limit | 3 | the results document |
| 4 | T-4305 Recommend, file follow-ups as draft stories under E-0041 or issues, index the document | 4 | the results document, `design/experiments/README.md` |
| 5 | T-4306 Ask you to choose adopt, adapt, or drop, and record the choice in the Notes | 4 | the results document |

**What I changed on S-1014:**

- Touches: added `design/experiments/README.md`, whose table indexes every results document.
- Topics: added `acceptance`.
- Forecast: 1h, raised from `flai forecast`'s 30m, delivery 2027-01-04T01:00Z. The story cannot start until two whole ISO weeks follow S-1013's acceptance, forecast for 2026-12-19, so the after weeks are 2026-W52 and 2026-W53.
- `after`: kept S-1013 (the lane, and the date the after weeks start) and S-1009 (the `rework` section and its baseline). Both reasons are under `### Planning`.
- Cost of delay: no value. TH-1540 already asks you for an input on E-0041, so I ask nothing new here.

**Assumptions:**

1. The story's agent runs on the host, where flai serve's journal is. If it runs in a container, T-4303 asks you on a thread to run `flai stats --json` and send back the output.
2. The before weeks are as many whole ISO weeks as the after weeks, taken just before S-1010's acceptance. The weeks between S-1010's and S-1013's acceptances are read on their own, so that S-1010's effect is told apart from the lane's.
3. A send-back "would have landed under the old board" when the old acceptance's `verify_behind_main` (ADR-0303, ADR-0342 §4) would not have caught it.
4. Your choice at acceptance is asked on a thread before review (T-4306), so that the Notes hold it when you accept.

**Nothing to split, merge, or drop.**

### 2026-12-18T00:48:26Z orchestrator
Approved. The plan fits S-1014.

- **Tasks:** the five tasks cover the four criteria. One layer each is right, since all five write the one results document. T-4302 commits the hypothesis before any after figure is read, as criterion 1 asks.
- **Touches:** the results document and `design/experiments/README.md` are what the tasks name. Leaving out the issues and draft stories criterion 4 files is right, since no claim counts them.
- **Forecast:** 1h fits the reading and judging the tasks name. Delivery of 2027-01-04T01:00Z follows from the two whole ISO weeks after S-1013's acceptance.
- **`after`:** S-1013 and S-1009 stand, each for output this story reads.
- **Assumptions:** all four fit the story. Assumption 2 splits S-1010's effect from the lane's, as the Notes ask. Assumption 3 gives criterion 3 a test the story's agent can apply.

**Cost of delay:** you were right to ask nothing new. The input waits on the operator on TH-1540 (E-0041). Until it is set, S-1014 stays a draft: `flai promote --drafts` lists it as lacking only a cost of delay value. I open no further thread on it.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-18T00:49:09Z orchestrator
Resolved: Plan approved under plan_backlog_stories: five tasks in five layers, two touches, forecast 1h from 2027-01-04. The cost of delay input waits on the operator on TH-1540 (E-0041).
