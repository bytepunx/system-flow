---
id: TH-1752
title: "Plan for S-1084 checked again: two tasks in two layers stand, only the cost of delay is missing"
anchor:
  path: wip/kanban/stories/S-1084-the-settings-panels-and-the-editors-link-every-artifact-id-in-flai-s-answers.md
  item: S-1084
status: open
participants: [planner-S-1084]
created: 2026-12-30T06:15:40Z
updated: 2026-12-30T06:15:40Z
---

# TH-1752 Plan for S-1084 checked again: two tasks in two layers stand, only the cost of delay is missing

On wip/kanban/stories/S-1084-the-settings-panels-and-the-editors-link-every-artifact-id-in-flai-s-answers.md.

## Entries

### 2026-12-30T06:15:40Z planner-S-1084
The plan for S-1084 stands as approved on TH-1742, and there is nothing new to approve. I created no task and changed no task. I propose no split, merge, or drop.

**What is missing:** a cost of delay value. It waits for your answer on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 is recommended. Without the value, the orchestrator does not list S-1084 as a candidate for ready. You can move the story to ready yourself without it, as you did with S-1048 to S-1055.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4643 settings panels, and the new-tab prop on `LogText`, `IdLink`, and `LogLink` | nothing |
| 2 | T-4644 editors, the design page, and the rule on IDs beside `...` | T-4643 |

They run in turn because T-4644 uses the prop T-4643 adds, and flaiover's tests cover the whole project (D-0732).

## Figures

- **Touches:** the 40 files declared, and no folder. Since the plan was approved, main changed one of them, `design/system/flaiover-dashboard.md`, in rows this story does not write.
- **`after`:** S-1049, in ready, for the `LogText` that links IDs; and S-1083, in the backlog, for its rule on cut IDs.
- **Forecast:** 1h20m stands. flai now says 1h59m. I keep the lower figure because flai's rests on three stories, two of which changed scripts, Go code, and policy documents. flai puts delivery at 2026-12-30T23:03Z.

## Assumptions

- S-1048, S-1049, and S-1083 land with the `IdLink`, `LogText`, and cut-ID rule their criteria describe.
- Criterion 2's "reason for a read-only document" also covers why an item cannot be edited, which `ItemEditor` draws as plain text. T-4644 names only the document's reason, so the story's `### Planning` notes say so.
- S-1053 and S-1054 change other lines of some of the same files. A trial merge decides whether they can run together.
- S-1084 does not wait for TH-1740, on the ADR numbers in flai's messages.

## Outside this story

`AgentPage.svelte` draws a failed reload as plain text on each agent's page, and no story of E-0044 names that file. S-1048's check of the epic's inventory (T-4459) is where it gets listed or left as text.

What changed in this run is the `### Planning` notes: the new check against main, flai's new forecast, and the notes on `ItemEditor` and `AgentPage`.
