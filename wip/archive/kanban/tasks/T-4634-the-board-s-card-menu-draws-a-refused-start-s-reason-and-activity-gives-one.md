---
id: T-4634
type: task
nature: remediation
title: The board's card menu draws a refused start's reason, and Activity gives one step one button
status: done
parent: S-1071
owner: alex
created: 2026-12-29T20:32:40Z
updated: 2026-12-29T20:35:03Z
transitions:
  - to: ready
    at: 2026-12-29T20:33:08Z
    by: agent-S-1071
  - to: in-progress
    at: 2026-12-29T20:33:14Z
    by: agent-S-1071
  - to: done
    at: 2026-12-29T20:35:03Z
    by: agent-S-1071
stream: S-1071
tags: []
touches: [flaiover/src/lib/refusal.ts, flaiover/src/lib/refusal.test.ts, flaiover/src/lib/components/Refusal.svelte, flaiover/src/lib/components/Refusal.svelte.test.ts, flaiover/src/lib/components/StoryAgent.svelte, flaiover/src/lib/components/StoryAgent.svelte.test.ts, flaiover/src/lib/components/ActivityView.svelte, flaiover/src/lib/components/ActivityView.svelte.test.ts, flaiover/src/lib/components/PlanAction.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/routes/board/+page.svelte, flaiover/src/routes/board/cardmenu.svelte.test.ts, design/system/flaiover-dashboard.md, docs/users/flaiover.md, design/issues/I-0562-a-refusal-written-in-go-carries-only-actions-so-a-step-kept-in-a-shell-cannot.md]
usage:
  source: log
  seconds: 109
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 92
      output: 2417
      cache_read: 549834
      cache_write: 21763
      cost: 0.3328
---
# T-4634 The board's card menu draws a refused start's reason, and Activity gives one step one button

## Work

From the second review of the diff, at 55c67fca6:

- The board's card menu (Start agent, Retry, Plan) shows a refusal's words alone: draw its actions, and the guide's reason and Why, under the notice.
- Activity draws Restart the agent beside Retry: one step has one button (S-1072).
- Where a page leaves out a step it has a button for, the line on the shell says "Another way", not "This step".

## Done when

- Tests cover each of the three, what an action drawn by the planner's, analyzer's, orchestrator's, and roles' pages and by Plan does once it passes, and Plan's item changing.
- The dashboard's design and the users guide say so.

## Notes

None.
