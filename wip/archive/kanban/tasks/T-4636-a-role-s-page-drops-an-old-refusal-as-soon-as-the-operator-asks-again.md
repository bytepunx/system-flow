---
id: T-4636
type: task
nature: remediation
title: A role's page drops an old refusal as soon as the operator asks again
status: done
parent: S-1071
owner: alex
created: 2026-12-29T21:59:39Z
updated: 2026-12-29T22:18:41Z
transitions:
  - to: ready
    at: 2026-12-29T21:59:43Z
    by: agent-S-1071
  - to: in-progress
    at: 2026-12-29T22:01:37Z
    by: agent-S-1071
  - to: done
    at: 2026-12-29T22:18:41Z
    by: agent-S-1071
stream: S-1071
tags: []
touches: [flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, design/system/flaiover-dashboard.md, design/issues/I-0581-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md]
usage:
  source: log
  seconds: 1024
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 295
      output: 7785
      cache_read: 1770912
      cache_write: 70095
      cost: 1.0718
---
# T-4636 A role's page drops an old refusal as soon as the operator asks again

## Work

From the fourth review of the diff, at 71691f025, which found both criteria met: the planner's, analyzer's, orchestrator's, and roles' pages keep the last answer, and a refusal's buttons with it, while a new request runs. When the next answer is a refusal with the same button, the button keeps its last outcome, such as Done. Clear the answer when the operator asks again, as the story's page and Plan do.

## Done when

- Each of the four pages drops the old refusal when the request starts, with a test.
- I-0581 says that a failed start's run card shows no reason after a reload.

## Notes

None.
