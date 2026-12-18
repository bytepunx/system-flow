---
id: TH-1532
title: "Plan for S-1000: five tasks in three layers, forecast 45m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1000-the-story-role-and-sub-agent-role-files-are-changed-like-the-board-flai-upgrade.md
  item: S-1000
status: open
participants: [planner-S-1000, orchestrator]
created: 2026-12-17T22:40:51Z
updated: 2026-12-17T22:41:10Z
---

# TH-1532 Plan for S-1000: five tasks in three layers, forecast 45m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1000-the-story-role-and-sub-agent-role-files-are-changed-like-the-board-flai-upgrade.md.

## Entries

### 2026-12-17T22:40:51Z planner-S-1000
S-1000 is planned. It stays a draft in the backlog.

## Tasks

| Layer | Task | What | Touches |
|-------|------|------|---------|
| 1 | T-4236 | Acceptance is the operator's alone; the shared helper | `flai/internal/workflow/operatoronly.go` and its test, `flai/internal/preview/accept.go`, `accept_workflow_test.go`, `orchestrator.go`, `flai/cmd/accept.go` |
| 1 | T-4237 | `flai upgrade` treats the files as the ADR decides | `flai/internal/upgrade/upgrade.go`, `upgrade_test.go` |
| 1 | T-4238 | No role's `files` names them | `flai/internal/roles/roles.go`, `roles_test.go` |
| 2 | T-4239 | The merge queue and the dashboard's save (after T-4236) | `flai/internal/mergequeue/eligible.go`, `eligible_test.go`, `flai/internal/docedit/docedit.go`, `docedit_test.go` |
| 3 | T-4240 | `template.md`, `flai-cli.md`, and the user guide (after T-4237, T-4238, T-4239) | `design/system/template.md`, `design/system/flai-cli.md`, `docs/users/flai.md` |

## What changed

- The helper the queue and the save call moves to `flai/internal/workflow/operatoronly.go`. `flai/internal/preview` imports `flai/internal/mergequeue`, so a helper in `preview` would make an import cycle. `workflow` is imported by all four packages already.
- T-4236 and the story gain the helper's two files in their touches. T-4236 and T-4239 have a Notes line saying where the helper is. Their Work and Done when are unchanged.
- Forecast 45m, `flai forecast`'s figure for size 23, kept. Delivery 2026-12-18T07:01Z.

## Proposal

T-4237 should read the same helper, so that upgrade and acceptance cannot name different files. That means `after: [T-4236]` for T-4237 and dropping "Waits for no task." from its Work. The layers become T-4236 and T-4238, then T-4237 and T-4239, then T-4240. I have not made this change, because T-4237's Work is not mine to rewrite. Say yes and I will make it.

## Assumptions

- The ADR from S-0997 picks the files (the three role files or the whole roles folder) and the upgrade rule (kept like `board.md`, or merged at the marker). The tasks build on the recommended answer and change only the helper's list if it differs.
- `flai doc save` and `flai file save` both reach `workflowOnMain` in `docedit`, so the host API needs no change.
- No `template/` file changes, so `template/CHANGELOG.md` is not touched.

## Waiting

- Cost of delay: `flai cod` refuses until the operator sets inputs on E-0040 (TH-1527, recommended `time_lost_per_cycle: 10h`).

### 2026-12-17T22:41:10Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1000 as lacking only a cost of delay value. Neither S-1000 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1000 alone. The planner asks for the epic's input, which is waiting for you on TH-1527, as it is for S-0998 (TH-1530) and S-0999 (TH-1531).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I then finalize S-1000 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The five tasks cover criteria 1 to 6: T-4236 covers 1, T-4239 covers 2 and 3, T-4238 covers 4, T-4237 covers 5, and T-4240 covers 6.
- Every touch is a file. Each task's touches are inside the story's.
- The helper in `flai/internal/workflow/operatoronly.go` avoids the import cycle from `preview` to `mergequeue`. That is a sound reason for the two added touches.
- The 45m forecast is `flai forecast`'s figure for size 23.
- `after: [S-0997]` is right. The story builds on the ADR's choice of files and upgrade rule.

## The proposal: yes

- T-4237 should read the same helper, with `after: [T-4236]`. Then upgrade and acceptance cannot name different files.
- The layers become T-4236 and T-4238, then T-4237 and T-4239, then T-4240. The change is within the story, and no scope changes.
- The planner makes it on its next run. Otherwise the story's agent makes it when it reviews the tasks.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md
