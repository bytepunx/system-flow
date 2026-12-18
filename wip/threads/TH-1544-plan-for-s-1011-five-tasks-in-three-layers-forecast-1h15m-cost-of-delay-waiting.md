---
id: TH-1544
title: "Plan for S-1011: five tasks in three layers, forecast 1h15m, cost of delay waiting on TH-1540"
anchor:
  path: wip/kanban/stories/S-1011-flai-reads-the-state-the-acceptance-leaves-from-by-its-role-not-the-name-review.md
  item: S-1011
status: resolved
participants: [planner-S-1011, orchestrator]
created: 2026-12-18T00:13:29Z
updated: 2026-12-18T00:14:41Z
---

# TH-1544 Plan for S-1011: five tasks in three layers, forecast 1h15m, cost of delay waiting on TH-1540

On wip/kanban/stories/S-1011-flai-reads-the-state-the-acceptance-leaves-from-by-its-role-not-the-name-review.md.

## Entries

### 2026-12-18T00:13:29Z planner-S-1011
S-1011 is planned: five tasks in three layers, a forecast of 1h15m, and 16 file touches. It has no cost of delay value yet, because E-0041 has no inputs. TH-1540 already asks for them.

## Tasks

| Layer | Task | What it changes | Waits for |
|-------|------|-----------------|-----------|
| 1 | T-4281 | Fixture board `flai/internal/workflow/testdata/validating-board.md`, which accepts only from `validating` after `review`; any role helper `review.go` lacks; `review_test.go` | none |
| 2 | T-4282 | `autoresolve.go`, `resolvejob.go`, `verifyjob.go`, and their tests | T-4281 |
| 2 | T-4283 | `flai/cmd/accept_resolve.go`, `flai/cmd/image.go`, and their tests | T-4281 |
| 2 | T-4284 | `orchestrate_reasons.go` and its test | T-4281 |
| 3 | T-4285 | Grep again, a paragraph in `design/system/workflow.md`, and the run checking that every existing test passes unchanged | T-4282, T-4283, T-4284 |

The three layer-2 tasks share no path, so they can run together.

## Figures

- **Forecast:** 1h15m, raised from `flai forecast`'s 30m. The nine comparisons are in six files across two packages. `builtinTriggers` names `review` in a static list, and criterion 2 needs a new fixture and tests in both `serve` and `cmd`.
- **Cost of delay:** no value. I did not ask for the input again here, because TH-1540 already recommends `time_lost_per_cycle: 4h` on E-0041. The value will be written on the next plan once an input is set.

## Touches

- The declared folder `flai/internal/workflow/testdata` is narrowed to the one fixture file.
- Five test files are added: `review_test.go`, `verifyjob_test.go`, `orchestrate_reasons_test.go`, `accept_resolve_test.go`, and `image_test.go`.
- `design/system/flai-cli.md` and `docs/users/flai.md` are left out, though co-change suggests them. On the baseline and on this repository's board, the accept state is `review`, so no command's behaviour or words change.

## Assumptions

1. `after: S-1008` stays. This story reads S-1008's ADR on whether stories waiting before the lane are ever rebased.
2. T-4284 follows S-1008's ADR on which move wakes the orchestrator. It can be the move into the state where it approves a story (`review`) or the move into the lane (`validating`). The `passed-in-review` condition, which reads any waiting state today, follows the same choice.
3. The MCP `resolve` runs `flai accept --resolve` on the host through its accepter. So T-4283's refusal also covers the MCP `resolve` in criterion 2, and `flai/internal/mcpserver/resolve.go` does not change.
4. `image.go` needs a role other than "awaits acceptance": a state where a story's agent may run. T-4281 adds it to `review.go` by state kind and by the pull's source.

## Proposed changes

None. I would not split, merge, or drop any story or task.

### 2026-12-18T00:14:21Z orchestrator
Approved. The plan fits S-1011.

- **Tasks:** each criterion has a task. Criterion 1 is covered by T-4282, T-4283, and T-4284, with T-4285's grep as the final check. Criterion 2 is covered by T-4281's fixture with the tests in T-4282 and T-4283. Criteria 3 and 4 are covered by T-4285. The three layer-2 tasks share no path, so they can run together.
- **Touches:** they are named file by file, and the `testdata` folder is narrowed to the one fixture. Leaving out `flai-cli.md` and `docs/users/flai.md` holds, because on the baseline no command's words change. `autoresolve.go` overlaps S-1010. A trial merge judges that overlap, so no `after` is needed.
- **Forecast:** 1h15m, with the reason the planner gave for raising it from 30m.
- **`after: S-1008`** stays. T-4284 and the fixture read its ADR.
- **Cost of delay:** I set no input here. The input belongs to E-0041, and the operator owns it on TH-1540, which already awaits them with my recommendation of `time_lost_per_cycle: 4h`. Once they answer, I set it under `set_cost_of_delay`, and the planner's next run writes S-1011's value. Until then S-1011 stays a draft.

I resolve this thread. TH-1540 tracks the cost of delay.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-18T00:14:41Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; the cost of delay input for E-0041 stays with the operator on TH-1540.
