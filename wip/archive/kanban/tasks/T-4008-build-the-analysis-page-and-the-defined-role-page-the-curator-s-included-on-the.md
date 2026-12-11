---
id: T-4008
type: task
nature: feature
title: Build the Analysis page and the defined-role page, the curator's included, on the AgentPage layout, and retire StrategicAgentPanel
status: done
parent: S-0947
owner: alex
created: 2026-12-11T19:13:52Z
updated: 2026-12-11T20:13:31Z
transitions:
  - to: ready
    at: 2026-12-11T20:02:19Z
    by: agent-S-0947
  - to: in-progress
    at: 2026-12-11T20:02:20Z
    by: agent-S-0947
  - to: done
    at: 2026-12-11T20:13:31Z
    by: agent-S-0947
stream: S-0947
tags: [dashboard]
touches: [flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/StrategicAgentPanel.svelte, flaiover/src/routes/workflow/analyzer/+page.svelte, flaiover/src/routes/workflow/analyzer/analyzer.svelte.test.ts, "flaiover/src/routes/workflow/[role]/+page.svelte", design/components/flaiover/src/lib/components/AnalyzerPanel.examples.json, design/components/flaiover/src/lib/components/StrategicAgentPanel.examples.json, design/system/component-library.md, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts]
after: [T-4007]
usage:
  source: log
  seconds: 670
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 78
      output: 509
      cache_read: 4975705
      cache_write: 151121
      cost: 2.0439
---
# T-4008 Build the Analysis page and the defined-role page, the curator's included, on the AgentPage layout, and retire StrategicAgentPanel

## Work

Rebuild `AnalyzerPanel.svelte` and `RolePage.svelte` (`/workflow/<role>`, which serves the curator and each defined role) on T-4006's `AgentPage`, each section they show today in a tab, the controls in the header, and keep the analyzer's examples in step with its props. Waits for T-4006, whose layout it uses; runs beside T-4007, with no file in common.

## Done when

The two components' tests pass with every section reachable by its tab, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
