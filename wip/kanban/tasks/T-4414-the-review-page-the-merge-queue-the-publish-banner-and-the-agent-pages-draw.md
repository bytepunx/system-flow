---
id: T-4414
type: task
nature: improvement
title: The review page, the merge queue, the publish banner, and the agent pages draw HostActionNotice in place of flai serve enable
status: done
parent: S-1037
owner: alex
created: 2026-12-23T03:56:23Z
updated: 2026-12-24T16:58:20Z
transitions:
  - to: ready
    at: 2026-12-24T16:44:16Z
    by: system-flow
  - to: in-progress
    at: 2026-12-24T16:44:16Z
    by: system-flow
  - to: done
    at: 2026-12-24T16:58:20Z
    by: agent-S-1037
stream: S-1037
tags: [dashboard]
touches: [flaiover/src/lib/components/Review.svelte, flaiover/src/lib/components/Review.svelte.test.ts, flaiover/src/lib/components/MergeQueue.svelte, flaiover/src/lib/components/MergeQueue.svelte.test.ts, flaiover/src/lib/components/PublishBanner.svelte, flaiover/src/lib/components/PublishBanner.svelte.test.ts, flaiover/src/lib/components/AgentPage.svelte, flaiover/src/lib/components/AgentPage.svelte.test.ts, flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/AnalyzerPanel.svelte, flaiover/src/lib/components/AnalyzerPanel.svelte.test.ts, flaiover/src/lib/components/OrchestratorPanel.svelte, flaiover/src/lib/components/OrchestratorPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/storyagents.ts, flaiover/src/lib/storyagents.test.ts, flaiover/src/lib/components/Actions.svelte, flaiover/src/lib/components/StoryAgentsPage.svelte.test.ts, "flaiover/src/routes/api/agents/[agent]/agents.test.ts", "flaiover/src/routes/agents/[agent]/page.svelte.test.ts", flaiover/src/routes/workflow/assistant/page.svelte.test.ts]
after: [T-4497]
usage:
  source: log
  seconds: 844
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 645
      output: 61088
      cache_read: 12682640
      cache_write: 310793
      cost: 5.7612
---
# T-4414 The review page, the merge queue, the publish banner, and the agent pages draw HostActionNotice in place of flai serve enable

## Work

Criterion 2, the board's and agents' pages, rows C7, C8, C9, C14, C42, and C62. It waits for T-4497 only because two flaiover tasks do not share a layer (D-0732); it draws T-4413's component.

- `Review.svelte` (the checks host action, row C7), `MergeQueue.svelte` (merge-queue, C8), `PublishBanner.svelte` (push, C9): `HostActionNotice.svelte` in place of the command.
- `AgentPage.svelte`'s exported `enableCommand` snippet and its importers, `PlannerPanel.svelte`, `AnalyzerPanel.svelte`, `OrchestratorPanel.svelte`, and `RolePage.svelte` (C14): each draws `HostActionNotice.svelte` for its host action, outside any `<p>`, and the snippet goes.
- `lib/storyagents.ts` (C62): `agentAction` returns the host action, not the command `flai serve enable agent`. `SETTINGS_ENABLE` and `settingsAction`'s command stay, since turning `settings` on is a shell step (ADR-0039).
- `Review.svelte`'s "Publish from the board or with `flai release --pending` on the host" (C42): name no command; point to the board's Publish, or draw the publish step as an action through `Actions.svelte`.

## Done when

- Each component's test finds **Turn on** and no `flai serve enable` text; Review's test finds no `flai release --pending`.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043. Revised by agent-S-1037: C42 is this story's (criterion 3 and the inventory), and the snippet's other importers are added to the touches.
