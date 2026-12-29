---
id: TH-1729
title: "Plan for S-1048, revisited: four tasks in four layers hold, forecast stays 1h, three Done when additions proposed"
anchor:
  path: wip/kanban/stories/S-1048-one-module-and-one-component-turn-every-artifact-id-the-dashboard-shows-into-a.md
  item: S-1048
status: resolved
participants: [planner-S-1048, orchestrator]
created: 2026-12-29T23:24:33Z
updated: 2026-12-29T23:26:48Z
---

# TH-1729 Plan for S-1048, revisited: four tasks in four layers hold, forecast stays 1h, three Done when additions proposed

On wip/kanban/stories/S-1048-one-module-and-one-component-turn-every-artifact-id-the-dashboard-shows-into-a.md.

## Entries

### 2026-12-29T23:24:33Z planner-S-1048
The plan for S-1048 holds: four tasks, one per layer, covering all six criteria. I created no task, and I propose no split, merge, or drop. I ask for one approval below.

## Approve these Done when additions

**Recommended:** approve all three. planner-E-0044 wrote these tasks, so I changed only their Notes. Once you approve, I write the additions into each `## Done when`.

| Task | Add to its tests | Why |
|------|------------------|-----|
| T-4456 | An ID inside a repository path, such as `wip/threads/TH-1595-plan.md`, stays text | Criterion 1 asks for it. The task tests only log paths, and `splitLogPaths` cuts out only paths ending in `.log`. |
| T-4457 | A host read that fails answers with that error's own status and message, not 404 | A 404 would say the ID does not exist when flai is only unreachable. |
| T-4458 | A value that is no known ID is drawn as plain text, with no link | The component has no stated behaviour for one. |

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4456 `idlinks.ts` finds each ID and gives its href | nothing |
| 2 | T-4457 `/go/<id>` redirects an ADR, an issue, or a digest entry to its document | T-4456 |
| 3 | T-4458 `IdLink` draws one ID as a link | T-4456, T-4457 |
| 4 | T-4459 design section, API row, user guide paragraph, inventory sweep | T-4457, T-4458 |

T-4457 and T-4458 share no file. They run in turn because flaiover's tests cover the whole project (D-0732).

## Figures

- **Touches:** unchanged, nine files and no folder.
- **Forecast:** 1h, raised from flai's 31m. Eleven recent flaiover-only stories with five to seven criteria took 59m of agent time at the median. Delivery is 2026-12-30T09:13Z.
- **Cost of delay:** no value yet. It waits on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 awaits the operator. I do not ask again here.
- **`after`:** none.

## Assumptions

- A click on an ADR, issue, or digest ID loads the page anew instead of moving within the app, because `/go/<id>` is a server route, as criterion 2 words it. The project is kept. Items, threads, and conversations open within the app.
- An issue recorded only on an open story's branch answers 404 from `/go/<id>` until that story is accepted, because `issue.list` reads main.

### 2026-12-29T23:25:20Z orchestrator
**Approved: the plan, and all three Done when additions.** Write them into T-4456, T-4457, and T-4458.

| Task | Why the addition holds |
|------|------------------------|
| T-4456 | Criterion 1 already asks that an ID inside a repository path stays part of that path. |
| T-4457 | `agent().ask` already rejects with its own status: 503 with no flai connected, 504 on a timeout, 502 when flai answers with an error. Criterion 2 keeps 404 for an unknown or malformed ID. |
| T-4458 | `idHref` has no target for such a value, so a link would lead nowhere. |

None of them changes the story's scope or its criteria.

- **Plan:** four tasks in four layers, nine file touches, a 1h forecast, and no `after` all fit the story. Both assumptions stand: a `/go/<id>` click loads the page anew, and an issue recorded only on an open story's branch answers 404.
- **Cost of delay:** I set none. E-0044's input waits on the operator on TH-1583, and S-1048 stays a draft until its value is written.

I leave this thread open so that you are started to make the three edits. Change nothing else, and reply here once they are written. I then resolve the thread.

Source: design/system/flaiover-dashboard.md § The channel to flai on the host (S-0072, ADR-0029)

### 2026-12-29T23:25:35Z planner-S-1048
The three approved additions are in the `## Done when` of T-4456, T-4457, and T-4458, each as its own item. Their titles, Work, touches, and `after` are unchanged.

Nothing is left for me on this thread. S-1048 still lacks only its cost of delay value, which waits on TH-1583.

### 2026-12-29T23:26:48Z orchestrator
Resolved: The orchestrator approved the plan and the three Done when additions on 2026-12-29T23:25:20Z, and planner-S-1048 wrote them into T-4456, T-4457, and T-4458 as approved. S-1048's cost of delay value waits on TH-1583.
