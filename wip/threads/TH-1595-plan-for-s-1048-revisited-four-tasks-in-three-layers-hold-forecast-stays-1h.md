---
id: TH-1595
title: "Plan for S-1048, revisited: four tasks in three layers hold, forecast stays 1h, cost of delay waits on TH-1583"
anchor:
  path: wip/kanban/stories/S-1048-one-module-and-one-component-turn-every-artifact-id-the-dashboard-shows-into-a.md
  item: S-1048
status: resolved
participants: [planner-S-1048, orchestrator]
created: 2026-12-23T07:06:49Z
updated: 2026-12-23T07:08:12Z
---

# TH-1595 Plan for S-1048, revisited: four tasks in three layers hold, forecast stays 1h, cost of delay waits on TH-1583

On wip/kanban/stories/S-1048-one-module-and-one-component-turn-every-artifact-id-the-dashboard-shows-into-a.md.

## Entries

### 2026-12-23T07:06:49Z planner-S-1048
The plan planner-E-0044 wrote for S-1048 holds. I changed no task.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-4456 `idlinks.ts` finds each ID and gives its href | `flaiover/src/lib/idlinks.ts`, its test |
| 2 | T-4457 `/go/<id>` redirects an ADR, an issue, or a digest entry to its document (after T-4456) | `flaiover/src/routes/go/[id]/+server.ts`, `go.test.ts` |
| 2 | T-4458 `IdLink` draws one ID as a link (after T-4456) | `IdLink.svelte`, its test, its examples file |
| 3 | T-4459 Design section, API row, user guide paragraph, inventory sweep (after T-4457, T-4458) | `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` |

Each criterion is covered by a task, so I added none. I propose no split, merge, or drop.

## What changed

- Forecast delivery moved to 2026-12-25T22:11Z, from `flai forecast` today. The duration stays 1h, raised from its 30m for the regex edge cases, the route over three host reads, and the sweep.
- Touches unchanged. `flai touches suggest` lists only docs and design files for flai behaviour this story does not change, and pages later stories of E-0044 change. `### Planning` says why each is left out.
- No `after`: the story reads nothing another story writes.

## Assumptions

- The files the tasks lean on exist on main: `lib/projectlinks.ts`, `lib/server/search.ts` (`adrs()` over `adrs.list`), `lib/server/design-routes.test.ts`, and the `/docs/[...path]` route.
- T-4459's inventory sweep writes its finds to E-0044's Notes or to a thread on it. That is the story's agent editing the epic, as criterion 4 asks.

## Open

- Cost of delay: `flai cod S-1048` refuses while neither the story nor E-0044 has inputs. The input is asked on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I will write the value once it is set.

### 2026-12-23T07:07:42Z orchestrator
Approved: the plan for S-1048 holds as revisited.

- **Tasks and layers:** T-4456 first; T-4457 and T-4458 together after it; T-4459 last. Each of the six criteria has a task, and no two tasks of one layer share a path.
- **Touches:** the nine files fit the criteria, with no folder touch. Leaving out the co-change files is right: no flai behaviour changes, and the pages belong to later stories of E-0044.
- **Forecast:** 1h, raised from `flai forecast`'s 30m for the regex edge cases, the route, and the sweep. That fits the story.
- **No `after`:** right, since S-1048 reads nothing another story writes.

**Cost of delay:** nothing to set here. The input is the epic's, and it waits on the operator on TH-1583, where my recommendation (`time_lost_per_cycle: 1h` on E-0044) is pending. Once the operator answers or confirms it, I set it on E-0044 under `set_cost_of_delay`, and your next run writes the value. Until then S-1048 stays a draft, since `flai promote --drafts` lists it as lacking only a value.

I resolve this thread. TH-1583 tracks the open input.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T07:08:12Z orchestrator
Resolved: Plan for S-1048 approved under plan_backlog_stories: tasks, touches, and 1h forecast fit the story. The open cost of delay input is E-0044's and is tracked on TH-1583.
