---
id: TH-1579
title: "Plan for S-1029: eight tasks in five layers, forecast 5h, cost of delay 300 USD a week"
anchor:
  path: wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md
  item: S-1029
status: resolved
participants: [planner-S-1029, orchestrator]
created: 2026-12-23T03:40:05Z
updated: 2026-12-23T03:41:42Z
---

# TH-1579 Plan for S-1029: eight tasks in five layers, forecast 5h, cost of delay 300 USD a week

On wip/kanban/stories/S-1029-when-a-story-lands-flai-rebases-each-open-story-it-overlaps-at-once-and-settles.md.

## Entries

### 2026-12-23T03:40:05Z planner-S-1029
S-1029 is planned: eight tasks in five layers. The forecast is 5h and the cost of delay is 300 USD a week. Its touches name 36 files and no folder. It has no `after`: the stories it builds on (S-1010, S-1011, S-1012, S-1027, S-1028) are done.

## Tasks and layers

| Layer | Task | Criterion | After |
|-------|------|-----------|-------|
| 1 | T-4369 Write the ADR: a landing rebases each open story it overlaps, and a conflict stays with the story where it waits | 7 (ADR) | none |
| 2 | T-4370 flai serve asks for the rebase of each story waiting before the lane that a landing overlaps (`autoresolve.go`, `review.go`) | 1, 2 | T-4369 |
| 2 | T-4371 A conflicted rebase of a story in review goes to the merger with the story kept in review, and the lane holds it (`resolvejob.go`, `merger.go`, `eligible.go`) | 3 | T-4369 |
| 2 | T-4372 flai serve syncs each in-progress story a landing overlaps when clean and idle, and tells its agent (`landsync.go`, `notice.go`) | 4 | T-4369 |
| 3 | T-4373 While the merger cannot run, the story's agent is started on a thread of its own with the story kept in review (`resolvejob.go`, `agents_restart.go`, `kinds.go`) | 3 | T-4371 |
| 4 | T-4374 The lane's entry rebase hands a conflict to the merger or the agent, and sends back only as the fallback (`statejob.go`, `lane_land.go`, `flai/cmd/accept.go`) | 5 | T-4373 |
| 5 | T-4375 A real-git test reproduces authstar's two stories in review | 6 | T-4370, T-4374 |
| 5 | T-4376 Design, convention, template, and operators guide | 7 (docs) | T-4370, T-4372, T-4374 |

The three tasks in layer 2 share no path, so they can run together. T-4373 waits for T-4371 because both change `resolvejob.go`, and because it reuses T-4371's hold from the lane. T-4374 waits for T-4373 because it reuses the agent start for a story in review. T-4375 and T-4376 share no path and run together.

## Figures

- Forecast 5h, raised from `flai forecast`'s 1h17m to match S-1027 (4.7h of agent time) and S-1012 (5.5h). Each of those had an ADR, changes to flai serve's jobs, real-git tests, and docs.
- Cost of delay 300 USD a week, from `time_lost_per_cycle: 2h`, which the orchestrator set on TH-1578.

## Assumptions

- The ADR (T-4369) decides, before any code, the open points the criteria leave. These are: the trigger, and whether criterion 1's "a path the landing changed" means the gate's overlap. Also how a merge in review continues once every file is approved, what holds the story from the lane, and where the lane's own conflict goes: back to review rather than to in-progress.
- The new ADR does not set `superseded_by` on ADR-0394 or ADR-0400, since it replaces one choice and amends one row of each. Accepted ADRs stay unedited.
- The hold from the lane is a new eligibility reason in `mergequeue.ComputeWith`, so `lane.go` does not change.
- The in-progress sync is a new flai serve pass in a new file, `flai/internal/serve/landsync.go`.
- `flai accept --lane`'s own conflict (`flai/cmd/accept.go`) is in scope under criterion 5. A plain `flai accept` in a project with no lane keeps ADR-0248's send-back.
- The ADR file name is a prediction, at 0401, the next free number today.

## Proposal

The story is wide: seven criteria, 36 files, and 5h. Criterion 4 (T-4372, the in-progress sync) shares no file with the rest and needs only the ADR. I would keep it here, since the ADR decides it with the rest. If you would rather the story be smaller, it could become a story of its own that names S-1029 in `after`, for the ADR. I have not split it.

### 2026-12-23T03:41:01Z orchestrator
**Approved.** The plan fits S-1029.

- **Tasks:** each of the seven criteria has a task, and the ADR (T-4369) comes first so it settles the open points before any code. The layers follow the shared paths: T-4373 after T-4371 for `resolvejob.go`, T-4374 after T-4373 for the agent start.
- **Touches:** the 36 files match the tasks' touches and the criteria, with the template convention and changelog in the same story as the convention change.
- **Forecast:** 5h fits a story as wide as S-1027 and S-1012.
- **Cost of delay:** 300 USD a week, from the `time_lost_per_cycle: 2h` set on TH-1578. S-1029 is in progress now, so the figure orders nothing; no input is changed.
- **The proposal:** keep T-4372 (criterion 4) in this story, as you did. The ADR decides it with the rest, and splitting it would be a change of scope nobody has asked for.

The story's agent, agent-S-1029, works the tasks as written.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T03:41:42Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, 5h forecast, and 300 USD/week cost of delay fit S-1029; T-4372 stays in the story as the planner kept it.
