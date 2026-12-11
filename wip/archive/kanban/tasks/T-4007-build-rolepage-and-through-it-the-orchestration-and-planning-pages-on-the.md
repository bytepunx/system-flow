---
id: T-4007
type: task
nature: feature
title: Build RolePage, and through it the Orchestration and Planning pages, on the AgentPage layout with every section they show today
status: done
parent: S-0947
owner: alex
created: 2026-12-11T19:13:49Z
updated: 2026-12-11T20:01:59Z
transitions:
  - to: ready
    at: 2026-12-11T19:46:25Z
    by: agent-S-0947
  - to: in-progress
    at: 2026-12-11T19:46:25Z
    by: agent-S-0947
  - to: done
    at: 2026-12-11T20:01:59Z
    by: agent-S-0947
stream: S-0947
tags: [dashboard]
touches: [flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/routes/workflow/orchestrator/+page.svelte, flaiover/src/routes/workflow/orchestrator/orchestrator.svelte.test.ts, flaiover/src/routes/workflow/planner/+page.svelte, flaiover/src/routes/workflow/planner/planner.svelte.test.ts, flaiover/src/routes/api/orchestrator/+server.ts, flaiover/src/routes/api/orchestrator/orchestrator.test.ts, flaiover/src/lib/strategic.ts, design/components/flaiover/src/lib/components/OrchestratorPanel.examples.json, design/components/flaiover/src/lib/components/PlannerPanel.examples.json]
after: [T-4006]
usage:
  source: log
  seconds: 934
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 118
      output: 520
      cache_read: 7273103
      cache_write: 260111
      cost: 3.0032
---
# T-4007 Build RolePage, and through it the Orchestration and Planning pages, on the AgentPage layout with every section they show today

## Work

Rebuild `OrchestratorPanel.svelte` and `PlannerPanel.svelte` on T-4006's `AgentPage`, each section they show today in a tab (such as Overview, Runs, Settings, and Activity), the controls in the header, and keep their examples in step with their props. Waits for T-4006, whose layout it uses; runs beside T-4008, with no file in common.

## Done when

The two panels' tests pass with every section reachable by its tab, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
