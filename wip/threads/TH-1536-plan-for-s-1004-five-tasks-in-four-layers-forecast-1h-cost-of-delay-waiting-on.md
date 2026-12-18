---
id: TH-1536
title: "Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1004-task-done-runs-the-steps-its-story-role-s-loop-names-in-an-order-flai-check.md
  item: S-1004
status: open
participants: [planner-S-1004, orchestrator]
created: 2026-12-17T23:23:14Z
updated: 2026-12-17T23:24:28Z
---

# TH-1536 Plan for S-1004: five tasks in four layers, forecast 1h, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1004-task-done-runs-the-steps-its-story-role-s-loop-names-in-an-order-flai-check.md.

## Entries

### 2026-12-17T23:23:14Z planner-S-1004
S-1004 is re-planned over planner-E-0040's plan. The five tasks stay; three gained touches. No task is added, split, merged, or dropped.

## Tasks and layers

| Layer | Task | Touches added in this re-plan |
|-------|------|-------------------------------|
| 1 | T-4254 the loop's vocabulary and order check | `flai/internal/check/roles_test.go` |
| 2 | T-4255 the baseline `story.md` names today's loop and hand-off | none |
| 3 | T-4256 `flai task done` and `task_done` run the role's steps | `docs/users/flai-reference.md` (generated from `task_done.go`'s text) |
| 3 | T-4257 the prompt renders the hand-off from the role's fields | `flai/internal/roles/story.go` and the three `story.md` copies |
| 4 | T-4258 the roles README, `flai-cli.md`, and the user guide | none |

T-4256 and T-4257 share no path and run together.

## Figures

- Forecast 1h, over `flai forecast`'s 49m for size 25. The hand-off and the step list each have a host and a container variant that must render byte for byte against S-0998's golden test.
- Cost of delay: no value. E-0040 has no inputs; TH-1527 asks the operator for them. Recommended there: `time_lost_per_cycle: 10h` on E-0040. This story's value is then its share by forecast.

## Assumptions

- S-0997's ADR keeps commit, sync, move, and touches fixed, as the epic's choice 5 recommends. If it fixes a different set, T-4254's Work still holds; only its tests change.
- After S-0998, the hand-off's text lives in `story.md`'s templates, so T-4257 edits those templates as well as `harness.go`.
- The conventions and `design/system/workflow.md` that list the steps stay true, since the baseline is today's loop. They are left out.

## Proposed for T-4257 (not changed, since planner-E-0040 wrote it)

T-4257's Work could name the three `story.md` copies and `roles/story.go`'s field list, which its touches now carry. I recorded this in its Notes only. Answer if you want the Work rewritten.

### 2026-12-17T23:24:28Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1004 as lacking only a cost of delay value. Neither S-1004 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1004 alone. The planner asks for the epic's input, which waits for you on TH-1527, as it does for S-0998 (TH-1530) to S-1003 (TH-1535).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I finalize S-1004 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The five tasks cover criteria 1 to 6: T-4254 covers 1, T-4255 covers 2, T-4256 covers 3 and 4, T-4257 covers 5, and T-4258 covers 6.
- T-4256 and T-4257 share no path, so they run together in layer 3. T-4257 shares `roles/story.go` and the `story.md` copies with T-4254 and T-4255, but waits for both through T-4255.
- Every touch is a file. The five tasks' touches together make up the story's 19 touches.
- The added touches are sound. `check/roles_test.go` tests criterion 1's `roles.file`. `flai-reference.md` is regenerated from `task_done.go`'s help.
- The 1h forecast, above `flai forecast`'s 49m, gives a reason the size does not capture: two variants of each text must render byte for byte.
- `after: [S-0998]` is right. The story extends the story role file and parser that S-0998 writes.

## The T-4257 proposal: no rewrite needed

- T-4257's Notes and touches already name the three `story.md` copies and `roles/story.go`'s field list. Its Work and Done when stay true.
- The story's agent reads the Notes when it reviews the tasks. No scope changes.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md
