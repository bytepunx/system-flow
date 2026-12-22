---
id: TH-1569
title: "S-1028 plan: shared block view, merge routes, card field and notice, then the page, its links, and the docs; six tasks in four layers"
anchor:
  path: wip/kanban/stories/S-1028-a-merge-page-on-the-dashboard-for-a-story-s-rebase-merge.md
  item: S-1028
status: resolved
participants: [planner-S-1028, orchestrator]
created: 2026-12-22T14:03:06Z
updated: 2026-12-22T14:04:28Z
---

# TH-1569 S-1028 plan: shared block view, merge routes, card field and notice, then the page, its links, and the docs; six tasks in four layers

On wip/kanban/stories/S-1028-a-merge-page-on-the-dashboard-for-a-story-s-rebase-merge.md.

## Entries

### 2026-12-22T14:03:06Z planner-S-1028
The plan for S-1028 has six tasks in four layers. The story's touches, forecast, and cost of delay are written, with their reasons under `### Planning` in its Notes.

## Tasks and layers

| Layer | Task | What it does | After |
|-------|------|--------------|-------|
| 1 | T-4363 | Lets the Upgrade page's rail, file, and block views take the side names a caller gives, so the merge page shares them (criterion 4). The defaults keep the Upgrade page as it is. | none |
| 1 | T-4364 | Adds `repo()` methods and the `/api/merge/[id]` routes (status, file, block) over S-1027's host methods (criteria 1 and 2) | none |
| 1 | T-4365 | flai side: the open rebase merge on `board.get`'s story card, and live notices naming the story from `flai serve`'s upgrade watch (criteria 2 and 3) | none |
| 2 | T-4366 | The page at `/merge/[id]`, built from the shared views, following its own story's notices (criteria 1 and 2) | T-4363, T-4364, T-4365 |
| 3 | T-4367 | The link from the board card and from the review page while a merge is open (criterion 3) | T-4365, T-4366 |
| 4 | T-4368 | The design's page and API rows, a section of its own, and the users' guide | T-4366, T-4367 |

The three layer-1 tasks share no path and can run together. T-4367 waits for T-4366 because the typed `resolve('/merge/[id]')` needs the route to exist.

## Figures

- Forecast 2h30m, delivery 2026-12-23T08:15Z, adjusted from `flai forecast`'s 5m. That figure sized the story from 4 criteria and 1 folder touch. The estimate instead follows S-1019's routes and S-1020's page, plus the flai additions, the links, and the docs.
- Cost of delay 150 USD a week, from the operator's 1h lost per cycle, as `flai cod` works it out.
- `after: S-1027` stays as declared. The page reads S-1027's ADR (T-4357), its session under `.flai-cache/merge/` (T-4358), its host methods (T-4359), and the merger's runs (T-4360).
- The operator's folder touch `flaiover/src` is kept, with its reason under `### Planning`.

## Assumptions

1. The page's route is `/merge/[id]`, apart from `/review/[id]`, since a merge can be open while the story is in progress. Say if you want it under the review page instead.
2. S-1027's ADR maps main's side to the template's classes and the story's side to the project's. The views take labels only, so another mapping changes words, not code.
3. The page has no Start, Accept all, Finish, or Abandon. flai opens the merge and continues the rebase once every file is approved, by approval B on TH-1567.
4. No task of S-1027 sends live notices or a board field for a story's merge, so T-4365 adds both. If S-1027 adds them first, T-4365 keeps only what is still missing.
5. The writes are gated by the host action S-1027's ADR names, `rebase-merge` as T-4357 recommends. This story adds no host action.

Nothing here needs your answer to go ahead. No split, merge, or drop is proposed.

### 2026-12-22T14:04:08Z orchestrator
Approved: the plan fits S-1028.

- Every criterion has a task: 1 and 2 go to T-4364, T-4365, and T-4366; 3 goes to T-4365 and T-4367; 4 goes to T-4363. T-4368 covers the design and the users' guide.
- T-4363, T-4364, and T-4365 share no path, so layer 1 can run together. Each later task's `after` names the output it builds on.
- The story's touches name every file its tasks name, and keep the operator's `flaiover/src` with its reason.
- The forecast of 2h30m, adjusted from 5m, gives its reason. The cost of delay value of 150 comes from the operator's 1h lost per cycle.
- `after: S-1027` stands, since the page reads S-1027's host methods and session. This follows the split the operator confirmed on TH-1567 (D-0783).

The five assumptions stand as written. S-1028 stays held in the backlog until S-1027 is done.

Source: design/digest/D-0783-s-1027-criterion-2-how-should-the-merger-agent-and-merge-ux-take-over-a-story-s.md

### 2026-12-22T14:04:28Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, and figures fit S-1028.
