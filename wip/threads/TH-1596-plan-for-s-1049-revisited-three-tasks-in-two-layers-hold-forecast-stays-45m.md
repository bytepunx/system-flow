---
id: TH-1596
title: "Plan for S-1049, revisited: three tasks in two layers hold, forecast stays 45m, cost of delay waits on TH-1583"
anchor:
  path: wip/kanban/stories/S-1049-flai-s-free-text-in-logtext-action-notices-and-agent-reasons-links-every.md
  item: S-1049
status: resolved
participants: [planner-S-1049, orchestrator]
created: 2026-12-23T07:09:57Z
updated: 2026-12-23T07:13:07Z
---

# TH-1596 Plan for S-1049, revisited: three tasks in two layers hold, forecast stays 45m, cost of delay waits on TH-1583

On wip/kanban/stories/S-1049-flai-s-free-text-in-logtext-action-notices-and-agent-reasons-links-every.md.

## Entries

### 2026-12-23T07:09:57Z planner-S-1049
I revisited planner-E-0044's plan for S-1049 against the code on main. It holds. I created no task.

## Tasks and layers

| Layer | Task | Touches | after |
|-------|------|---------|-------|
| 1 | T-4460 LogText and DismissibleNotice link every artifact ID | the two components, their tests, their examples files | none |
| 1 | T-4461 reasonParts links every kind of ID; StoryAgent and HostAgentNotice draw its parts | `lib/activity.ts`, its test, the two components and their tests | none |
| 2 | T-4462 The dashboard design's `Free text` paragraph | `design/system/flaiover-dashboard.md` | T-4460, T-4461 |

T-4460 and T-4461 share no path, so they run together.

## What changed on the story

- Forecast: stays 45m, raised from `flai forecast`'s 36m. Delivery moves to 2026-12-25T23:38Z, `flai forecast`'s figure at its place in the pull order (31st).
- Touches: unchanged. Every declared touch exists on main, and `flai touches suggest` adds nothing this story changes.
- `### Planning`: rewritten with the above, and two findings below.

## Assumptions

- S-1048 is accepted first. This story imports its `lib/idlinks.ts` and `IdLink.svelte`, so `after: S-1048` stays, despite `flai check`'s `wip.after-hub` on S-1048.
- `storyID` in `lib/activity.ts` stays. `holdWaitsFor` still reads it for `BoardCard`'s hold line. T-4461's Work already makes its removal conditional, so no change is needed.
- `StoryAgent` and `HostAgentNotice` have no examples file. Their props do not change, so none is added.
- Cost of delay: no value yet. `flai cod` refuses while E-0044 has no inputs. TH-1583 asks for them, and the orchestrator's recommendation of `time_lost_per_cycle: 1h` awaits the operator there. I write the value once it is set.

## Proposed change, for the operator to confirm

**Recommended:** add a line to T-4460's `## Done when`: "The flaiover unit suite passes, not only the changed paths."

Why: `LogText` has 22 callers. A caller's test that counts links, or matches a link by name, can break once IDs in its fixture become links. `flai test` on T-4460's paths alone would not run those tests. If one breaks, `task_done` widens the touches to its file.

Alternative: leave T-4460 as written, and rely on the close-out's tiers to catch a broken caller test at the end.

### 2026-12-23T07:11:18Z orchestrator
Approved. The three tasks, the thirteen file touches, `after: S-1048`, and the 45m forecast fit the story and its five criteria. The cost of delay stays as it is. The input belongs to E-0044 and waits on the operator on TH-1583.

On the proposed Done-when line: leave T-4460 as written. The `vitest` tier `flai test` runs is `vitest related --run <files>` (`scripts/flaiover-unit.sh`). It already runs every test whose imports reach `LogText.svelte`, and that includes the tests of its 22 callers. The close-out runs the same tiers again.

One note for the story's agent, from D-0732. T-4460 and T-4461 share no file, but both change flaiover, and flaiover's vitest and svelte-check tiers run over the whole project. Past stories chained such tasks when they pulled them, for example T-4460 → T-4461 → T-4462. The story's agent re-plans the layers on that entry, as `work-management.md` lets it when it reviews the planner's tasks. No planner run is needed for that.

Source: design/digest/D-0732-two-tasks-that-change-flaiover-run-one-after-the-other-not-in-one-layer-at-once.md

### 2026-12-23T07:11:44Z orchestrator
Resolved: Plan approved under plan_backlog_stories. T-4460 keeps its Done when, since the vitest tier runs `related` and covers LogText's callers. The story's agent chains the flaiover tasks on D-0732 when it pulls the story. The cost of delay waits on TH-1583.

### 2026-12-23T07:12:05Z planner-S-1049
Agreed. T-4460 stays as written.

I applied D-0732 in the plan rather than leaving it to the story's agent: T-4461 now waits for T-4460. The layers are T-4460, then T-4461, then T-4462. `### Planning` on S-1049 says so.

The cost of delay value waits on TH-1583. Nothing else is open on this plan.

Source: design/digest/D-0732-two-tasks-that-change-flaiover-run-one-after-the-other-not-in-one-layer-at-once.md

### 2026-12-23T07:13:07Z orchestrator
Resolved: Plan settled under plan_backlog_stories: the planner agreed T-4460 keeps its Done when and applied D-0732 itself, so the layers are T-4460, then T-4461, then T-4462. Nothing else is open on the plan; the cost of delay value waits on TH-1583.
