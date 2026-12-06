---
id: T-3724
type: task
nature: remediation
title: The board draws the planner's dot on a backlog story and an epic it plans
status: done
parent: S-0875
owner: alex
created: 2026-12-06T07:32:04Z
updated: 2026-12-06T07:43:00Z
transitions:
  - to: ready
    at: 2026-12-06T07:39:28Z
    by: system-flow
  - to: in-progress
    at: 2026-12-06T07:39:29Z
    by: system-flow
  - to: done
    at: 2026-12-06T07:43:00Z
    by: agent-S-0875
stream: S-0875
tags: [dashboard]
touches: [flaiover/src/routes/board/board.svelte.test.ts, flaiover/src/routes/api/host-agent/host-agent.test.ts]
usage:
  source: log
  seconds: 211
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 17
      output: 3059
      cache_read: 1851718
      cache_write: 28308
      cost: 0.6431
---
# T-3724 The board draws the planner's dot on a backlog story and an epic it plans

## Work

No test feeds role runs into the board page. `board.svelte.test.ts` stubs `/api/host-agent` with no `roles`, and `host-agent.test.ts` has no roles case. So the path from `agent.status` to a card's dot (`roleRunsByItem` in `flaiover/src/routes/board/+page.svelte`, then `BoardCard` and `AgentDot`) is checked only piece by piece, and the story's goal names backlog stories.

Add a case to `host-agent.test.ts` that passes a role's `indicator` and its `running` runs through unchanged. Add a case to `board.svelte.test.ts` whose `/api/host-agent` stub answers the planner with `indicator: {hue: blue, icon: brain, label: planning}`. Its `running` holds one run on a backlog story and one on an epic, with epics shown. Assert that each of those two cards draws a dot with `data-indicator` set to the planner's key, and that a card with no run draws none.

Fix the page or `$lib/indicators.ts` only if the test fails. If it does, add the fixed file to this task's touches with `flai touches` and say why in the story's narrative. No `after`: it shares no path with T-3723 and reads nothing T-3723 writes, so the two tasks run together.

## Done when

- `board.svelte.test.ts` shows the planner's dot on a backlog story card and an epic card that a planner run is on, and on no other card.
- `host-agent.test.ts` shows a role's `indicator` and `running` reaching the board as flai gave them.
- `flai test` passes on the changed files.

## Notes
