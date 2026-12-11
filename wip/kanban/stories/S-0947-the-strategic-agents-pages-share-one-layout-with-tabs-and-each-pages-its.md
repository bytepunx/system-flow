---
id: S-0947
type: story
nature: feature
title: The strategic agents' pages share one layout with tabs, and each pages its activity log twenty entries at a time
status: in-progress
parent: E-0038
owner: alex
created: 2026-12-11T19:09:20Z
updated: 2026-12-11T19:51:30Z
transitions:
  - to: ready
    at: 2026-12-11T19:22:34Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T19:22:40Z
    by: agent-S-0947
tags: [dashboard]
topics: [agents, settings]
touches: [flaiover/src/lib/components/Tabs.svelte, flaiover/src/lib/components/Tabs.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/ActivityLog.svelte, flaiover/src/lib/components/ActivityLog.svelte.test.ts, flaiover/src/lib/components/StrategicAgentPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/strategic.ts, flaiover/src/lib/strategic.test.ts, flaiover/src/routes/api/orchestrator/+server.ts, flaiover/src/routes/api/planner/+server.ts, flaiover/src/routes/api/analyzer/+server.ts, "flaiover/src/routes/api/roles/[name]/+server.ts", design/components/flaiover/src/lib/components/Tabs.examples.json, design/components/flaiover/src/lib/components/AgentPage.examples.json, design/components/flaiover/src/lib/components/ActivityLog.examples.json, design/system/flaiover-dashboard.md, docs/users/flaiover.md, flaiover/src/lib/planner.ts, flaiover/src/lib/roles.ts, flaiover/src/routes/api/analyzer/analyzer.test.ts, flaiover/src/routes/api/orchestrator/orchestrator.test.ts, flaiover/src/routes/api/planner/planner.test.ts, "flaiover/src/routes/api/roles/[name]/roles.test.ts", flaiover/src/routes/workflow/analyzer/analyzer.svelte.test.ts, flaiover/src/routes/workflow/orchestrator/orchestrator.svelte.test.ts, flaiover/src/routes/workflow/planner/planner.svelte.test.ts]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1422
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-11
      ceremony: 1
      work: 27
  models:
    - model: claude-opus-5-5
      input: 272
      output: 1408
      cache_read: 14568052
      cache_write: 585568
      cost: 6.0401
  strategic:
    - kind: orchestrator
      seconds: 18
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 30
          cache_read: 168704
          cache_write: 24598
          cost: 0.0674
cost_of_delay:
  value: 48
  by: planner-E-0038
  at: 2026-12-11T19:20:50Z
forecast:
  duration: 1h
  delivery: 2026-12-11T23:54:00Z
  basis: "flai forecast: median 116 s per unit of size over 164 done feature stories on claude-opus-5-5 in the large band, times size 31 (5 criteria, 26 touches), kept as given."
  by: planner-E-0038
  at: 2026-12-11T19:18:22Z
finalized:
  by: orchestrator
  at: 2026-12-11T19:21:55Z
---
# S-0947 The strategic agents' pages share one layout with tabs, and each pages its activity log twenty entries at a time

## Goal

The Orchestration, Planning, and Analysis pages and the page of each other role, the curator's among them, are long pages of their own shape, and each shows every activity entry the role has logged at once. Give them one shared layout: the agent's name, state, and controls at the top, and its sections in tabs, such as Overview, Runs, Settings, and Activity, so the agent pages read alike and the new agents to come fit the same frame. Page each agent's activity log, twenty entries a page by default, newest first.

## Acceptance criteria

- [x] A shared `Tabs` component gives a keyboard-reachable tab list (`role="tablist"`, arrow keys move between tabs) whose selected tab is kept in the page's address, with examples under `design/components`.
- [ ] A shared agent page layout holds a header with the agent's name, its run state, and its controls, and its sections as tabs, and the Orchestration, Planning, and Analysis pages and the defined-role page (`/workflow/<role>`, the curator's included) are built on it with every section they show today.
- [ ] Each agent's activity log shows twenty entries a page by default, newest first, with next and previous pages and the total count, and the server sends only the page asked for.
- [ ] The page size can be changed on the page and is kept for the session, never above a bound the server enforces.
- [ ] `design/system/flaiover-dashboard.md`'s section on the strategic agents' pages and the matching sections of `docs/users/flaiover.md` describe the layout and the paging.

## Tasks
- T-4004 Add a shared Tabs component that keeps its selected tab in the page's address
- T-4005 Page a role's activity log on the server and show it twenty entries a page in an ActivityLog component
- T-4006 Write the shared AgentPage layout: a header with the agent's name, run state, and controls, its sections in Tabs, and the paged Activity tab
- T-4007 Build RolePage, and through it the Orchestration and Planning pages, on the AgentPage layout with every section they show today
- T-4008 Build the Analysis page and the defined-role page, the curator's included, on the AgentPage layout, and retire StrategicAgentPanel
- T-4009 Describe the shared agent page layout and the paged activity log in the dashboard design and the user guide

## Notes

The Tabs component is shared: the Harnesses page and the new agents' pages build on it. This story writes the strategic agents' pages section of `design/system/flaiover-dashboard.md` and the Planner, Orchestrator, and Analyzer sections of `docs/users/flaiover.md`.

### Planning

Touches, and where each came from:

- `flaiover/src/lib/components/Tabs.svelte` and its test and examples: layout. flaiover has no shared tabs; the only `role="tablist"` is inline in `design/Gallery.svelte` (T-4004).
- `flaiover/src/lib/components/ActivityLog.svelte` and its test and examples, `flaiover/src/lib/strategic.ts` and its test, and the endpoints `flaiover/src/routes/api/{orchestrator,planner,analyzer}/+server.ts` and `api/roles/[name]/+server.ts`: layout. The pages fetch their data, activity included, from these endpoints, which page nothing today (T-4005).
- `flaiover/src/lib/components/AgentPage.svelte` and its test and examples, `StrategicAgentPanel.svelte`: layout. The shared parts of the strategic pages are in `StrategicAgentPanel` today (T-4006).
- `OrchestratorPanel.svelte`, `PlannerPanel.svelte`, `AnalyzerPanel.svelte`, `RolePage.svelte`, their tests, and the examples that exist for the first three: layout, the pages rebuilt (T-4007, T-4008).
- `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`: the criteria name them (T-4009).
- Left out: what `flai touches suggest` ranks first for these seeds (`design/system/flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md`), flai's documents, which a dashboard-only change does not touch.

The story names no `after`: it reads nothing another open story writes.

Figures:

- Forecast 1h, delivery 2026-12-11T23:54:00Z: `flai forecast` as given, 116 s per unit of size over 164 done feature stories on claude-opus-5-5 in the large band, times size 31. Kept.
- Cost of delay 48.00 USD a week: `flai cod`, the 1h share of E-0038's 500 USD a week penalty over 10h25m forecast for its 14 open stories. Kept as computed.
