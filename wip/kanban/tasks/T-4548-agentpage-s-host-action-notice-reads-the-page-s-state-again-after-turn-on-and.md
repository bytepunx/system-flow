---
id: T-4548
type: task
nature: improvement
title: AgentPage's host action notice reads the page's state again after Turn on, and the guide and design name no flai serve enable for these pages
status: done
parent: S-1037
owner: alex
created: 2026-12-24T17:36:29Z
updated: 2026-12-24T17:44:37Z
transitions:
  - to: ready
    at: 2026-12-24T17:36:38Z
    by: agent-S-1037
  - to: in-progress
    at: 2026-12-24T17:36:39Z
    by: agent-S-1037
  - to: done
    at: 2026-12-24T17:44:36Z
    by: agent-S-1037
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/StoryAgentsPage.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, flaiover/src/routes/workflow/assistant/+page.svelte, flaiover/src/routes/workflow/assistant/page.svelte.test.ts, "flaiover/src/routes/workflow/[role]/+page.svelte", "flaiover/src/routes/agents/[agent]/+page.svelte", flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte, docs/users/flaiover.md, design/system/flaiover-dashboard.md, flaiover/src/routes/workflow/analyzer/+page.svelte, flaiover/src/routes/workflow/orchestrator/+page.svelte, flaiover/src/routes/workflow/planner/+page.svelte]
after: [T-4547]
usage:
  source: log
  seconds: 477
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 435
      output: 41031
      cache_read: 8371669
      cache_write: 209467
      cost: 3.8433
---
# T-4548 AgentPage's host action notice reads the page's state again after Turn on, and the guide and design name no flai serve enable for these pages

## Work

TH-1628, the orchestrator's review, which sits under the operator's send-back on TH-1637:

- `AgentPage.svelte` draws `<HostActionNotice {action} />` with no `onturnedon`, but the guide and the design say the page reads its state again once Turn on passes. AgentPage takes a callback and passes it on, and every caller reloads with it: the Story agent, Explorer, Verifier, Assistant, and role pages, and the Planner, Orchestrator, and Analyzer pages through RolePage.
- Stale lines:
  - `docs/users/flaiover.md`: Clean up says "the area shows the list and the command that turns the action on", and Start at boot says "the area names the command that turns the action on".
  - `design/system/flaiover-dashboard.md`: the rows for `/workflow/planner`, `/workflow/orchestrator`, `/workflow/analyzer`, and the Assistant and story agent Overviews still name `flai serve enable …`.

## Done when

- AgentPage's test clicks Turn on and finds the callback called, and each caller passes one.
- No line in the guide or the design names `flai serve enable` for a page S-1037 changed.
- `flai test` on the changed paths passes.

## Notes

Added by agent-S-1037 for TH-1628 and TH-1637.
