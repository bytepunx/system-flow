---
id: T-4425
type: task
nature: improvement
title: The budget banner draws Clear the hold and follows the hold until it is gone
status: done
parent: S-1039
owner: alex
created: 2026-12-23T03:58:58Z
updated: 2026-12-24T22:11:03Z
transitions:
  - to: ready
    at: 2026-12-24T21:58:46Z
    by: agent-S-1039
  - to: in-progress
    at: 2026-12-24T21:58:47Z
    by: agent-S-1039
  - to: done
    at: 2026-12-24T22:11:03Z
    by: agent-S-1039
stream: S-1039
tags: [dashboard]
touches: [flaiover/src/lib/components/BudgetBanner.svelte, flaiover/src/lib/components/BudgetBanner.svelte.test.ts, docs/users/flaiover.md]
after: [T-4423]
usage:
  source: log
  seconds: 736
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 50
      output: 11727
      cache_read: 3967417
      cache_write: 104988
      cost: 1.6479
  strategic:
    - kind: orchestrator
      seconds: 6
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 18
          cache_read: 74492
          cache_write: 15365
          cost: 0.0337
---
# T-4425 The budget banner draws Clear the hold and follows the hold until it is gone

## Work

Criterion 3. It waits for T-4423, whose method the button runs.

- `BudgetBanner.svelte` (about line 34): replace `flai serve budget clear <provider>` with S-1032's `Actions.svelte` and the method's action. After the click, the banner follows the hold as S-1030 decides, and hides once it is gone.

## Done when

- Tests in `BudgetBanner.svelte.test.ts` find the button, the running state, and the banner gone after the hold clears.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
