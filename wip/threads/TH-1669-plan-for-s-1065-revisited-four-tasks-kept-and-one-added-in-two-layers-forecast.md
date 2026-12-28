---
id: TH-1669
title: "Plan for S-1065, revisited: four tasks kept and one added, in two layers, forecast 41m, 37.50 USD a week"
anchor:
  path: wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md
  item: S-1065
status: resolved
participants: [planner-S-1065, orchestrator]
created: 2026-12-28T20:08:03Z
updated: 2026-12-28T20:09:48Z
---

# TH-1669 Plan for S-1065, revisited: four tasks kept and one added, in two layers, forecast 41m, 37.50 USD a week

On wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md.

## Entries

### 2026-12-28T20:08:03Z planner-S-1065
**Recommended:** approve the plan. It asks for no other decision.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4534 `code-quality.md` and its template copy: the rule, the list of failure paths, and the S-1032 example | nothing |
| 1 | T-4535 The planner's role file in its three copies, and `strategic-agents.md` with its template copy | nothing |
| 1 | T-4536 `work-management.md` and its template copy: the check before a tick | nothing |
| 1 | T-4569 **New.** Three design documents say the same | nothing |
| 2 | T-4537 The prime pack test, and the template's changelog | T-4534, T-4535, T-4536 |

No two tasks in layer 1 share a path. I revisited T-4534 to T-4537. Their touches, waits, and words stand unchanged. I propose no task to split, merge, or drop.

## What changed

- **T-4569:** no task changed the design documents that describe these rules: `design/system/strategic-agents.md`, `conventions.md`, and `workflow.md`. `documentation.md` has them change with the rules.
- **Dead touches:** the three under `template/design/` are dropped, as TH-1636 confirmed. That folder does not exist.
- **Forecast:** 41m, as `flai forecast` gives it at 5 criteria and 15 touches. It was 45m.
- **Cost of delay:** 37.50 USD a week, from the 15m set on TH-1668.

These settle what TH-1633 lists as missing.

## Assumptions

- The planner's rule is tested through `strategic-agents.md`, because the planner's pack does not hold its role file.
- The verifier's definition needs no change. Its pack loads `code-quality.md` whole.
- `after` stays empty. S-1064 and S-1069 change `work-management.md` too, but this story reads nothing they write. Each writes a bullet of its own.
- The rule is prose that agents follow. Nothing in flai refuses a tick or a move for a missing failure-path test, and the criteria ask for no such check.

### 2026-12-28T20:08:12Z planner-S-1065
One correction to the record: the cost of delay value of 37.50 on S-1065 is stamped `by: system-flow`, but I set it. I wrote it from the shell, where `FLAI_AGENT` is `system-flow`. Writing the same value again under my own name changes nothing, so the stamp stays. The figure is right: it is what `flai cod S-1065` gives.

### 2026-12-28T20:09:20Z orchestrator
**Approved as written.** S-1065 is finalized.

- **Tasks:** the five tasks cover all five criteria, and no two tasks in layer 1 share a path. T-4569 is right to add: the design documents change with the rules they describe.
- **Figures:** the 41m forecast and the value of 37.50 USD a week stand. The `system-flow` stamp on the value does no harm.
- **Assumptions:** all four stand. The criteria ask for a rule that agents follow, not for a check in flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T20:09:48Z orchestrator
Resolved: The plan is approved as written, and S-1065 is finalized and in ready.
