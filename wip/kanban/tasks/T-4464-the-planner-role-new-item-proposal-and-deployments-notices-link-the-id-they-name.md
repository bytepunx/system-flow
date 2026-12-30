---
id: T-4464
type: task
nature: improvement
title: The planner, role, new item, proposal, and deployments notices link the ID they name
status: done
parent: S-1050
owner: alex
created: 2026-12-23T05:55:35Z
updated: 2026-12-30T09:27:54Z
transitions:
  - to: ready
    at: 2026-12-30T09:22:39Z
    by: agent-S-1050
  - to: in-progress
    at: 2026-12-30T09:22:42Z
    by: agent-S-1050
  - to: done
    at: 2026-12-30T09:27:54Z
    by: agent-S-1050
stream: S-1050
tags: [dashboard]
touches: [flaiover/src/lib/components/PlannerPanel.svelte.test.ts, flaiover/src/lib/components/RolePage.svelte.test.ts, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/NewItemForm.svelte.test.ts, flaiover/src/lib/components/design/ProposeChange.svelte, flaiover/src/lib/components/design/ProposeChange.svelte.test.ts, flaiover/src/routes/ops/deployments/+page.svelte, flaiover/src/routes/ops/deployments/deployments.svelte.test.ts, "flaiover/src/routes/items/[id]/item.svelte.test.ts"]
after: [T-4463]
usage:
  source: log
  seconds: 312
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 41
      output: 8121
      cache_read: 3244918
      cache_write: 70528
      cost: 1.301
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

Criteria 2 and 4. It waits for T-4463, since both change flaiover, whose vitest and svelte-check tiers run over the whole project (D-0732); the story waits for S-1049's `LogText`.

- Each notice the component builds as a string, `planner started for E-nnnn …` in `PlannerPanel.svelte` and `PlanAction.svelte`, `… to run the role on S-nnnn …` in `RolePage.svelte`, `S-nnnn was created, but moving it … was refused` in `NewItemForm.svelte` and `design/ProposeChange.svelte`, and `S-nnnn's checks are queued …` and the deploy answers on `routes/ops/deployments/+page.svelte`, draws its ID as a link. Draw the notice with `LogText`, which keeps its wording.
- The message of each check finding the two forms list, and the reason the limit refused a deploy on the deployments page (`deployments-refused-reason`), go through `LogText`.

## Done when

- Each component's test finds a link for the ID its notice names, and the two forms' and the deployments page's for an ID in a finding and in a refusal's reason. `PlanAction.svelte` hands its notice to the item page, which draws it with `DismissibleNotice`, so its link is checked in `item.svelte.test.ts` (TH-1597).
- The two forms' tests cover a story created whose move was refused, and a create refused with findings; the deployments test covers a held checks request beside a queued one.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0044. Only the notice lines of `routes/ops/deployments/+page.svelte` change here; S-1054 changes its limit and lock lines.

Changed by planner-S-1050 on 2026-12-29, as approved on TH-1732: `LogText` alone draws the notices, and the second item of Done when. `PlannerPanel.svelte` and `RolePage.svelte` already use `LogText`, so each needs only a test.
