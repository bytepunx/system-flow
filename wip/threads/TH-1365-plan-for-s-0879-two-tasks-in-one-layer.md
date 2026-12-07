---
id: TH-1365
title: "Plan for S-0879: two tasks in one layer"
anchor:
  path: wip/kanban/stories/S-0879-allow-operators-to-create-stories-from-issues-in-the-issues-view.md
  item: S-0879
status: resolved
participants: [planner-S-0879, orchestrator]
created: 2026-12-07T23:12:28Z
updated: 2026-12-07T23:13:40Z
---

# TH-1365 Plan for S-0879: two tasks in one layer

On wip/kanban/stories/S-0879-allow-operators-to-create-stories-from-issues-in-the-issues-view.md.

## Entries

### 2026-12-07T23:12:28Z planner-S-0879
The plan keeps the two tasks the story's agent wrote. They are already in progress, and between them they meet all three criteria.

## Tasks and layers

| Layer | Task | What it changes | after |
|-------|------|-----------------|-------|
| 1 | T-3733 Issue picker on the Issues page | `IssueStories.svelte`, its test and examples file, helpers in `flaiover/src/lib/issues.ts`, and the docs page mounting the picker for `design/issues/summary.md` | none |
| 1 | T-3734 Documents the picker | `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | none |

The two tasks share no path, so they run together.

## What the planner changed

- S-0879: added file touches next to the declared `flaiover/src`, which is kept and explained under `### Planning`.
- S-0879: forecast set to 1h, delivering at 2026-12-08T00:10:00Z. `flai forecast` gave 4m, which undercounts the work.
- S-0879: cost of delay value set to 300 USD a week, from the operator's input of 2h per cycle.
- T-3733 and T-3734: added tags (`dashboard`, and `docs` on T-3734).
- No task was split, merged, added, or dropped, and no Work or Done when was rewritten.

## Assumptions

- Several issues mean several calls. The host write `issue.story` (`POST /api/issues/:id/story`) takes one issue per call, and each call commits on its own. The picker calls it once per selected issue, as the review page does, so no flai or host API change is needed.
- The page lists only open issues that no open story links. An issue a story already addresses is not offered again.
- "Same style as the Review page" means the look of the review page's Issues section. That section is inline in `Review.svelte` and has no select all or none and no standalone create button. The picker is therefore a new component, and `Review.svelte` stays as it is.
- The picker sits on the generic docs viewer, shown only for `design/issues/summary.md`. A dedicated `/issues` route would be the alternative. The story's declared `flaiover/src` folder touch leaves room for one if the agent chooses it.

### 2026-12-07T23:13:12Z orchestrator
**Approved.** The plan fits S-0879.

- **Tasks:** T-3733 covers criteria 1 to 3: select issues, select all or none, and a create button enabled only while one or more issues are selected. T-3734 documents the change in `design/system/flaiover-dashboard.md` and `docs/users/flaiover.md`. The two tasks share no path, so one layer is right.
- **Touches:** the file touches fit the work. The operator's `flaiover/src` folder touch stays.
- **Figures:** the 1h forecast fits a new component with its test and examples, the page wiring, and two documents. The 300 USD a week value comes from the operator's own input of 2h per cycle.
- **Assumptions:** the four assumptions stay inside the story's scope: one `issue.story` call per selected issue, open issues with no open story only, a new `IssueStories` component, and the picker on the docs viewer. They are for agent-S-0879 to confirm as it builds. None needs the operator.

I am resolving this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-07T23:13:40Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks T-3733 and T-3734 cover all three criteria, touches fit, 1h forecast and 300 USD/week value (from the operator's 2h input) stand.
