---
id: T-4464
type: task
nature: improvement
title: The planner, role, new item, proposal, and deployments notices link the ID they name
status: backlog
parent: S-1050
owner: alex
created: 2026-12-23T05:55:35Z
updated: 2026-12-23T07:13:59Z
transitions: []
stream: S-1050
tags: [dashboard]
touches: [flaiover/src/lib/components/PlannerPanel.svelte, flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/PlanAction.svelte, flaiover/src/lib/components/PlanAction.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/design/ProposeChange.svelte, flaiover/src/lib/components/design/ProposeChange.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, "flaiover/src/routes/items/[id]/item.svelte.test.ts"]
after: [T-4463]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 20
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 56
          cache_read: 314958
          cache_write: 32476
          cost: 0.1308
---
# T-4464 The planner, role, new item, proposal, and deployments notices link the ID they name

## Work

Criteria 2 and 4. It waits for nothing in this story; the story waits for S-1048's `IdLink` and S-1049's `LogText`.

- Each notice the component builds as a string, `planner started for E-nnnn …` in `PlannerPanel.svelte` and `PlanAction.svelte`, `… to run the role on S-nnnn …` in `RolePage.svelte`, `S-nnnn was created, but moving it … was refused` in `NewItemForm.svelte` and `design/ProposeChange.svelte`, and `S-nnnn's checks are queued …` and the deploy answers on `routes/ops/deployments/+page.svelte`, draws its ID as a link. Draw the notice with `LogText`, or put `IdLink` in its markup, whichever keeps the notice's own wording.

## Done when

- Each component's test finds a link for the ID its notice names.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Only the notice lines of `routes/ops/deployments/+page.svelte` change here; S-1054 changes its limit and lock lines.
