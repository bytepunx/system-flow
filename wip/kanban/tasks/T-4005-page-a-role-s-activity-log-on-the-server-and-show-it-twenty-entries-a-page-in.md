---
id: T-4005
type: task
nature: feature
title: Page a role's activity log on the server and show it twenty entries a page in an ActivityLog component
status: done
parent: S-0947
owner: alex
created: 2026-12-11T19:13:35Z
updated: 2026-12-11T19:39:36Z
transitions:
  - to: ready
    at: 2026-12-11T19:28:53Z
    by: agent-S-0947
  - to: in-progress
    at: 2026-12-11T19:28:53Z
    by: agent-S-0947
  - to: done
    at: 2026-12-11T19:39:36Z
    by: agent-S-0947
stream: S-0947
tags: [dashboard]
touches: [flaiover/src/lib/components/ActivityLog.svelte, flaiover/src/lib/components/ActivityLog.svelte.test.ts, flaiover/src/lib/strategic.ts, flaiover/src/lib/strategic.test.ts, flaiover/src/lib/planner.ts, flaiover/src/lib/roles.ts, flaiover/src/routes/api/orchestrator/+server.ts, flaiover/src/routes/api/orchestrator/orchestrator.test.ts, flaiover/src/routes/api/planner/+server.ts, flaiover/src/routes/api/planner/planner.test.ts, flaiover/src/routes/api/analyzer/+server.ts, flaiover/src/routes/api/analyzer/analyzer.test.ts, "flaiover/src/routes/api/roles/[name]/+server.ts", "flaiover/src/routes/api/roles/[name]/roles.test.ts", design/components/flaiover/src/lib/components/ActivityLog.examples.json, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/routes/workflow/analyzer/analyzer.svelte.test.ts, flaiover/src/routes/workflow/orchestrator/orchestrator.svelte.test.ts, flaiover/src/routes/workflow/planner/planner.svelte.test.ts]
after: [T-4004]
usage:
  source: log
  seconds: 643
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 126
      output: 602
      cache_read: 7744320
      cache_write: 167616
      cost: 3.1536
---
# T-4005 Page a role's activity log on the server and show it twenty entries a page in an ActivityLog component

## Work

Give the orchestrator's, planner's, analyzer's, and a role's endpoints `offset` and `limit` for the activity entries, newest first, with the total count, the limit 20 by default and bounded on the server, the paging worked out in `flaiover/src/lib/strategic.ts`. Write `ActivityLog.svelte`: the entries of one page, next and previous, the total, and a page size the operator may change, kept for the session. Add its examples. First layer, beside T-4004, with no file in common.

## Done when

Tests cover the paging bounds, the default of 20, the total, and the component's controls, and the flaiover tiers pass under `flai test` on the files.

## Notes
