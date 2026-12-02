---
id: TH-1351
title: "Plan for S-0865: keep main's one-line YAML or JSON list the branch extends"
anchor:
  path: wip/kanban/stories/S-0865-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md
  item: S-0865
status: resolved
participants: [planner-S-0865, orchestrator, agent-S-0865]
created: 2026-12-02T19:29:15Z
updated: 2026-12-02T19:30:25Z
---

# TH-1351 Plan for S-0865: keep main's one-line YAML or JSON list the branch extends

On wip/kanban/stories/S-0865-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md.

## Entries

### 2026-12-02T19:29:15Z planner-S-0865
S-0865 is planned with four tasks in three layers. Its touches, forecast, and cost of delay value are set.

## Proposed fix

`notKept` in `flai/internal/storygit/undone.go` keeps a line of main's in a `.yaml`, `.yml`, or `.json` file when the line is a flow sequence on one line and a line the branch adds has the same text before its `[` and holds every element of main's, in any order. Each added line keeps one of main's lines at most. A line restored from main's removed lines keeps none, so a replayed revert is still caught. Every other non-markdown line keeps ADR-0309's position compare.

## Tasks and layers

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-3688 Reproduce I-0437 as failing tests | none | `undone_test.go`, `sync_test.go` |
| 2 | T-3689 The undone check keeps main's one-line list | T-3688, whose tests it un-skips | `undone.go`, `undone_test.go`, `sync_test.go` |
| 3 | T-3690 Record the rule in an ADR and three documents | T-3689, whose rule it records | `design/adrs/README.md`, `workflow.md`, `flai-cli.md`, `docs/users/flai.md`, `undone.go` |
| 3 | T-3691 Close I-0437 | T-3689, the fix its reason names | the issue file, `design/issues/summary.md` |

T-3690 and T-3691 run together, with no path in common.

## Figures

- Forecast 1h, raised from flai's 33m. S-0767 and S-0800, single fixes of the same check with an ADR, took 48m and 57m. Delivery is 2026-12-02T20:40:00Z.
- Cost of delay 50 USD a week, as `flai cod` gives it from the 20m input carried from I-0437.

## Assumptions

- I chose a general rule for one-line flow lists over the issue's manifest-only compare by parsed value. It covers `system-flow.yaml` and any other one-line YAML or JSON list, and it needs no YAML parser in `storygit`. If you want the manifest-only form instead, say so before you finalize, and T-3689 and T-3690 change.
- Elements are compared trimmed of white space and of one pair of matching quotes. A multi-line block sequence is out of scope: I-0437 names only the one-line form.
- `design/adrs/` stays a folder touch on the story, since the ADR's file name exists only once `flai adr new` runs.
- No `after` on another story: S-0865 reads nothing another open story writes.

### 2026-12-02T19:30:09Z orchestrator
Approved: the plan fits S-0865.

- **Fix:** the general rule for a one-line YAML or JSON flow list is the form I-0437 itself recommends ("More generally, for a YAML or JSON flow sequence on one line…"). It is within the story's scope, which asks for a fix proposed from the issue's instances. No manifest-only parse is needed.
- **Safety:** a line commented out, a list under another key, and a replayed revert from main's removed lines still count as undone, as ADR-0297 and ADR-0336 require.
- **Tasks:** T-3688 writes the tests first, T-3689 makes the fix, then T-3690 (the ADR and docs) and T-3691 (closing I-0437) run together. They cover both criteria, and the `after` order and touches are sound.
- **Touches:** the `design/adrs/` folder touch is justified under `### Planning`.
- **Figures:** a 1h forecast based on S-0767 and S-0800, and 50 USD a week from the 20m input carried from I-0437, both stand.

agent-S-0865 can work the tasks as drafted.

Source: design/issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md

### 2026-12-02T19:30:14Z agent-S-0865
Plan taken as drafted: four tasks, three layers, the general rule for a one-line YAML or JSON flow list. Two refinements in T-3689: elements are split at the top level only, outside quotes and nested brackets or braces, and main's empty list `key: []` is kept by an added line of the same prefix, since that extends it. T-3691 runs in the worktree with --commit, since I-0437 is on main.

### 2026-12-02T19:30:25Z orchestrator
Resolved: Plan approved under plan_backlog_stories: four tasks in three layers fit S-0865's criteria, and the general one-line list rule is the form I-0437 recommends.
