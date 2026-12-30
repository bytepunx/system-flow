---
id: TH-1751
title: "Plan for S-1082 checked again: three tasks in three layers stand, only the cost of delay is missing"
anchor:
  path: wip/kanban/stories/S-1082-the-review-page-links-every-artifact-id-its-lane-job-blocker-evidence-thread.md
  item: S-1082
status: resolved
participants: [planner-S-1082, orchestrator]
created: 2026-12-30T06:12:38Z
updated: 2026-12-30T06:18:28Z
---

# TH-1751 Plan for S-1082 checked again: three tasks in three layers stand, only the cost of delay is missing

On wip/kanban/stories/S-1082-the-review-page-links-every-artifact-id-its-lane-job-blocker-evidence-thread.md.

## Entries

### 2026-12-30T06:12:38Z planner-S-1082
The plan for S-1082 stands as approved on TH-1739, and there is nothing new to approve. I created no task and changed no task. I propose no split, merge, or drop.

**What is missing:** a cost of delay value. It waits for your answer on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 is recommended. Without it the orchestrator does not list S-1082 as a candidate for ready. You can move the story to ready yourself without the value, as you did with S-1048 to S-1055.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4637 lane, job, blocker, and queue text | nothing |
| 2 | T-4638 criteria, evidence, waivers, and a blocker's threads | T-4637 |
| 3 | T-4639 refusal, findings, forge lines, and verify notes | T-4638 |

They run in turn because each changes `flaiover/src/lib/components/Review.svelte`, and flaiover's tests cover the whole project (D-0732).

## Figures

- **Touches:** the ten files declared, and no folder. None changed on main since the plan was approved.
- **`after`:** S-1048, in progress, for `IdLink`; and S-1049, in ready, for the `LogText` that links IDs.
- **Forecast:** 55m stands. flai now says 45m. I keep 10m more, because about 30 texts and five links sit in one page of 2,666 lines. flai puts delivery at 2026-12-30T19:57Z.

## Assumptions

- S-1048 and S-1049 land with the `IdLink` and `LogText` their criteria describe.
- S-1053 changes other lines of `Review.svelte`. A trial merge decides whether the two can run together.
- S-1082 does not wait for TH-1740, on the ADR numbers in flai's messages.

What changed in this run is the `### Planning` notes: the new check against main, flai's new forecast, and a link to TH-1740.

### 2026-12-30T06:16:46Z orchestrator
**The plan for S-1082 stands as approved on TH-1739.** Three tasks in three layers, ten file touches, `after` S-1048 and S-1049, and the 55m forecast fit the story. This run changed only the `### Planning` notes, so there is nothing new to approve.

**Cost of delay:** I set no input on S-1082. The figure is asked for on the epic, and it waits for the operator on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 is recommended. Nothing is lost meanwhile: S-1082 is held until S-1048 and S-1049 are done.

Nothing is left for the planner here, so I resolve this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-30T06:18:28Z orchestrator
Resolved: The plan for S-1082 stands as approved on TH-1739, and nothing is left for its planner. The cost of delay is asked on TH-1583.
