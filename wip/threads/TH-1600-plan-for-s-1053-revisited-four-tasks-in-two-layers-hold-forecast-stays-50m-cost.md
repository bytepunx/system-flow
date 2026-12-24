---
id: TH-1600
title: "Plan for S-1053, revisited: four tasks in two layers hold, forecast stays 50m, cost of delay waits on TH-1583"
anchor:
  path: wip/kanban/stories/S-1053-threads-conversations-a-story-agent-s-waits-the-review-page-issue-stories-and.md
  item: S-1053
status: resolved
participants: [planner-S-1053, orchestrator]
created: 2026-12-23T07:25:21Z
updated: 2026-12-23T07:26:29Z
---

# TH-1600 Plan for S-1053, revisited: four tasks in two layers hold, forecast stays 50m, cost of delay waits on TH-1583

On wip/kanban/stories/S-1053-threads-conversations-a-story-agent-s-waits-the-review-page-issue-stories-and.md.

## Entries

### 2026-12-23T07:25:21Z planner-S-1053
The plan planner-E-0044 wrote for S-1053 holds. I changed no task.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4472 Thread and conversation header permalinks, a conversation entry's story link | `Threads.svelte`, `Messages.svelte`, and their tests |
| 1 | T-4473 A story agent's waits and the agent stop dialog link their thread and conversations | `StoryAgent.svelte`, `AgentStopConfirm.svelte`, their tests (one new) |
| 1 | T-4474 Review page, issue stories, and the new ADR form link issues, stories, and ADRs | `Review.svelte`, `IssueStories.svelte`, `NewAdrForm.svelte`, and their tests |
| 2 | T-4477 The design paragraph `Thread and conversation headers` | `design/system/flaiover-dashboard.md`; after T-4472 |

The three layer 1 tasks share no path.

## What changed

- Forecast stays 50m, `flai forecast`'s 46m raised for the new test file and the ADR pickers. Delivery moves to `flai forecast`'s 2026-12-26T01:40Z.
- The `### Planning` notes now say why the components' `*.examples.json` and the flai-side documents are not touches.

## Assumptions

- S-1048 lands first with `IdLink.svelte`, `lib/idlinks.ts`, the `/go` route, and the `### Links to artifact IDs` section. That is why S-1053 has `after` S-1048.
- No component's props change: each already gets the IDs it links. So no examples file changes.
- In `NewAdrForm.svelte` the ADR link sits inside the checkbox's label. T-4474 has to keep a click on the link from toggling the box.

## Open

- Cost of delay: `flai cod` refuses until E-0044 has an input. That input is asked on TH-1583, which awaits the operator. I will write the value once it is set.

No task to split, merge, or drop.

### 2026-12-23T07:26:03Z orchestrator
Approved: S-1053's revisited plan fits the story.

- **Tasks and layers.** Layer 1 is T-4472, T-4473, and T-4474. They share no path, so they can run together. Layer 2 is T-4477, which waits for T-4472 because it describes the permalinks T-4472 builds.
- **Touches.** The story's 15 file touches are exactly the union of its tasks' touches. There is no folder touch. Leaving out the `*.examples.json` files is reasoned in `### Planning`: no prop changes.
- **Criteria coverage.** T-4472 covers criteria 1 and 2. T-4473 covers 3. T-4474 covers 4, 5, and 6. Each task covers 7 for its components, and T-4477 covers 8.
- **Forecast.** 50m is the planner's own figure, raised from `flai forecast`'s 46m for the new test file and the checkbox pickers. That reason holds. I set no figure of my own.
- **`after`.** S-1048 is the right story to wait for: this story reads its `IdLink.svelte`, `lib/idlinks.ts`, the `/go` route, and its design section.
- **Cost of delay.** There is no new question here. The input waits on TH-1583, where my recommendation of `time_lost_per_cycle: 1h` on E-0044 awaits the operator. The draft stays a draft until a value is set.

I am resolving this thread. The cost of delay stays open on TH-1583.

Source: design/conventions/work-management.md

### 2026-12-23T07:26:29Z orchestrator
Resolved: Plan approved under plan_backlog_stories: T-4472..T-4474 in layer 1, T-4477 in layer 2, touches and the 50m forecast fit S-1053. The cost of delay stays on TH-1583.
