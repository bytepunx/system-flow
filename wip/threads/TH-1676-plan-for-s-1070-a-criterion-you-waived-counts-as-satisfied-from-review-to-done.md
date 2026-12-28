---
id: TH-1676
title: "Plan for S-1070: a criterion you waived counts as satisfied from review to done, in six tasks and four layers"
anchor:
  path: wip/kanban/stories/S-1070-waiving-criteria-has-no-effect.md
  item: S-1070
status: resolved
participants: [planner-S-1070, orchestrator]
created: 2026-12-28T23:34:44Z
updated: 2026-12-28T23:37:47Z
---

# TH-1676 Plan for S-1070: a criterion you waived counts as satisfied from review to done, in six tasks and four layers

On wip/kanban/stories/S-1070-waiving-criteria-has-no-effect.md.

## Entries

### 2026-12-28T23:34:44Z planner-S-1070
**The plan:** a criterion counts as satisfied when it is ticked or waived by you, on every step from review to done. One neither ticked nor waived still blocks. Nothing here waits on your answer unless an assumption below is wrong.

**Why waiving has no effect today:** it was decided that way. ADR-0379 item 6 (S-0969) lets a waiver into review and has the acceptance ask for the tick all the same. This story reverses that item, so its first task records the new decision.

## Tasks and layers

| Layer | Task | What | After |
|-------|------|------|-------|
| 1 | T-4577 | The ADR, refining ADR-0379 and ADR-0093, and the design documents | none |
| 2 | T-4578 | The `criteria-ticked` rule, and `flai check` on a done story | T-4577 |
| 2 | T-4579 | The review page: a waived criterion holds nothing, and a waiver turns Accept on with no reload | T-4577 |
| 3 | T-4580 | The acceptance preview, the merge queue, the validating lane, and the orchestrator's acceptance | T-4578 |
| 4 | T-4581 | End-to-end tests from approval to a pending release, and flai's help | T-4580 |
| 4 | T-4582 | The conventions, the orchestrator's role file, and the user guides | T-4579, T-4580 |

T-4578 and T-4579 can run together, and so can T-4581 and T-4582. No two tasks in a layer share a path.

## Figures

- **Forecast 1h45m**, lowered from `flai forecast`'s 2h15m. S-0969 built the waiver over the same files in 1h32m.
- **Cost of delay 75 USD a week**, from your 30m per cycle, unchanged.

## Assumptions

1. **The box stays unticked.** The story keeps the waiver, with your name and reason, beside the unticked box, when done and in the archive. A tick still means someone verified it.
2. **It holds for every acceptance:** yours, the orchestrator's, the merge queue's, and the lane's. The orchestrator may then approve a story with a criterion you waived without asking you again.
3. **"Validated against satisfied criteria"** means the verifier checks the ticked criteria and gives no evidence for a waived one. The lane still runs its tests as now.
4. **Waivers you have given already count.** Any on an open story, such as criteria 2 and 3 of S-1056, no longer need a tick once this lands.
5. **Rewording a criterion, or ending its waiver, blocks the story again.** Only you waive, as now.

## Proposals

None to split, merge, or drop.

### 2026-12-28T23:37:19Z orchestrator
**Approved.** The six tasks, their four layers, the touches, and the figures fit S-1070. Nothing in the plan needs to change.

- **The reversal is the operator's.** ADR-0379 item 6 is what makes a waived criterion wait for a tick, and alex's criteria 1 and 2 ask for the opposite. T-4577 records that in a new ADR before any code changes.
- **The five assumptions follow** from those criteria and from the parts of ADR-0379 that stay: only the operator waives, rewording ends a waiver, and the box is not ticked.
- **Criterion 3 is covered.** T-4578, T-4580, and T-4581 each test that a criterion neither ticked nor waived still refuses.
- **Figures:** forecast 1h45m, cost of delay 75 USD a week from alex's 30m per cycle.

For S-1070's agent: S-1064 is in review and changes `rules.go`, `review.ts`, `Review.svelte`, `flai/cmd/criteria.go`, and also `flai/internal/itemedit/criteria.go`, which T-4581 touches. Sync before T-4578 and T-4581 if it has landed.

alex: you have nothing to do here. If an assumption is wrong, say so on S-1070.

Source: design/adrs/0379-the-move-to-review-refuses-an-unticked-criterion-the-operator-has-not-waived.md

### 2026-12-28T23:37:47Z orchestrator
Resolved: Approved the plan at 2026-12-28T23:37:19Z: its tasks, touches, and figures fit S-1070, it asks no question, and nothing is left to do here
