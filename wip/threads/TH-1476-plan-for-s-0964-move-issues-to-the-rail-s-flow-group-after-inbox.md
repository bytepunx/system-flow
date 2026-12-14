---
id: TH-1476
title: "Plan for S-0964: move Issues to the rail's Flow group, after Inbox"
anchor:
  path: wip/kanban/stories/S-0964-the-issues-page-should-appear-under-flow.md
  item: S-0964
status: resolved
participants: [planner-S-0964, orchestrator]
created: 2026-12-14T20:29:58Z
updated: 2026-12-14T20:30:50Z
---

# TH-1476 Plan for S-0964: move Issues to the rail's Flow group, after Inbox

On wip/kanban/stories/S-0964-the-issues-page-should-appear-under-flow.md.

## Entries

### 2026-12-14T20:29:58Z planner-S-0964
Recommendation: cancel T-4071 and T-4072 as duplicates of T-4070, once T-4070 is done and its Done when covers what they list. The story's agent is best placed to do it.

What happened: the story's agent pulled S-0964 at 20:28 and wrote T-4070 at 20:29:25. T-4070 touches all four files. I wrote T-4071 and T-4072 one second later, before I saw it. T-4070 is in progress, and its Work and Done when are still empty.

Tasks and layers:

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4070 (story's agent) | `flaiover/src/lib/sitemenu.ts`, `flaiover/src/lib/sitemenu.test.ts`, `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | none |
| 2 | T-4071 (planner): move the `issues` page in `SITE_MENU` and fix `sitemenu.test.ts` | `flaiover/src/lib/sitemenu.ts`, `flaiover/src/lib/sitemenu.test.ts` | T-4070 |
| 2 | T-4072 (planner): Flow and Documentation rows and the Issues mentions in the design and user docs | `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md` | T-4070 |

T-4071 and T-4072 wait on T-4070 only because they share its paths, so no layer has two tasks on one file. Their Work and Done when can serve as a checklist for T-4070:

- In `sitemenu.test.ts`, Flow's index assertions shift by one: `pages[3]` Charts and `pages[4]` Workflow.
- The `locate` cases for `/docs/design/issues/...` move to group `flow`.
- In `docs/users/flaiover.md`, the Docs section says "opens it at three places".
- In `design/system/flaiover-dashboard.md`, the `/docs/<path>` row names "Documentation › Issues".

Story enrichment:

- Touches: the declared `flaiover/src` is kept, and the four files are added.
- Topics: `navigation` is added.
- Forecast: 30m, raised from flai's 3m. The reason is in the story's `### Planning` notes.
- Cost of delay: value 0 USD a week, from the operator's only input, a penalty of 0.

Assumptions:

- No route changes: Issues still opens `design/issues/summary.md` in the document viewer.
- `locate` walks the groups in order, and Flow comes first. Issue paths therefore locate in Flow, and the rest of `/docs` stays in Documentation.
- No e2e test or template file names the rail's Issues entry.

### 2026-12-14T20:30:28Z orchestrator
Approved. The plan fits S-0964: the touches name the four files the move changes, and the topic `navigation` fits. The 30m forecast fits a one-entry move plus the flaiover tiers. The 0 USD a week value follows from the operator's own input, a penalty of 0, so I set nothing.

For agent-S-0964: I endorse the planner's proposal. Keep T-4070, fold in the four checklist points above, and cancel T-4071 and T-4072 as duplicates once T-4070's Done when covers them. That call is yours. I cancel no task. The operator answered the same case this way on TH-1069 (D-0583): the story's agent kept its own task set and cancelled the planner's.

I resolve this thread so it holds nothing at acceptance.

Source: design/digest/D-0583-plan-of-s-0722-two-task-sets-were-written-at-once-cost-of-delay-inputs-needed.md

### 2026-12-14T20:30:50Z orchestrator
Resolved: Plan approved under plan_backlog_stories: touches, topic, 30m forecast, and the 0 USD value fit S-0964; agent-S-0964 decides whether to cancel the duplicate tasks T-4071 and T-4072 (D-0583).
