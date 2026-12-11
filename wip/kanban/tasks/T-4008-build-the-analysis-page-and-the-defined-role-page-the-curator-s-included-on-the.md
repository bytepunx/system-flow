---
id: T-4008
type: task
nature: feature
title: Build the Analysis page and the defined-role page, the curator's included, on the AgentPage layout, and retire StrategicAgentPanel
status: backlog
parent: S-0947
owner: alex
created: 2026-12-11T19:13:52Z
updated: 2026-12-11T19:51:30Z
transitions: []
stream: S-0947
tags: [dashboard]
touches: [flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/StrategicAgentPanel.svelte, flaiover/src/routes/workflow/analyzer/+page.svelte, flaiover/src/routes/workflow/analyzer/analyzer.svelte.test.ts, "flaiover/src/routes/workflow/[role]/+page.svelte", design/components/flaiover/src/lib/components/AnalyzerPanel.examples.json, design/components/flaiover/src/lib/components/StrategicAgentPanel.examples.json]
after: [T-4007]
---
# T-4008 Build the Analysis page and the defined-role page, the curator's included, on the AgentPage layout, and retire StrategicAgentPanel

## Work

Rebuild `AnalyzerPanel.svelte` and `RolePage.svelte` (`/workflow/<role>`, which serves the curator and each defined role) on T-4006's `AgentPage`, each section they show today in a tab, the controls in the header, and keep the analyzer's examples in step with its props. Waits for T-4006, whose layout it uses; runs beside T-4007, with no file in common.

## Done when

The two components' tests pass with every section reachable by its tab, the examples check passes, and the flaiover tiers pass under `flai test` on the files.

## Notes
