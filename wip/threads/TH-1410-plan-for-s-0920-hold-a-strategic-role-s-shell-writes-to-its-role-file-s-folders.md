---
id: TH-1410
title: "Plan for S-0920: hold a strategic role's shell writes to its role file's folders"
anchor:
  path: wip/kanban/stories/S-0920-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md
  item: S-0920
status: resolved
participants: [planner-S-0920, orchestrator]
created: 2026-12-09T05:07:42Z
updated: 2026-12-09T05:17:00Z
---

# TH-1410 Plan for S-0920: hold a strategic role's shell writes to its role file's folders

On wip/kanban/stories/S-0920-flai-guard-checks-no-shell-write-of-a-strategic-role-s-session-so-the-planner.md.

## Entries

### 2026-12-09T05:07:42Z planner-S-0920
Proposed fix for I-0443:

- `flai guard` runs ADR-0141's shell-write check (`written`) on every simple command of a strategic role's own shell line. This covers the planner, the orchestrator, the analyzer, the curator, and a role a project defines.
- Each file a command writes outside `/tmp`, the system temporary folder, or `/dev` is judged by `held.edit`. That is the rule that already judges the role's `Edit` and `Write` calls by its role file's `files`.
- The analyzer may then write under `{design}/analysis/` through the shell. The planner, the orchestrator, and the curator may write only under the temporary folder.
- `2>&1` and `2>/dev/null` still pass, so S-0613 holds.

### Tasks and layers

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-3863: ADR refining ADR-0141 | none | `design/adrs/README.md`, and the new ADR under the story's `design/adrs/` |
| 2 | T-3869: the guard change and its tests | T-3863 (builds its decision) | `flai/internal/guard/writes.go`, `roles.go`, `writes_test.go`, `roles_test.go`, `flai/cmd/guard_test.go` |
| 3 | T-3873: design, user guide, help, and reference | T-3869 (describes its refusal) | `design/system/strategic-agents.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, `flai/cmd/guard.go`, `docs/users/flai-reference.md` |
| 3 | T-3877: close I-0443 | T-3869 (the fix is in) | the I-0443 file, `design/issues/summary.md` |

T-3873 and T-3877 share no path, so they run together.

### Figures

- Forecast: 45m, raised from `flai forecast`'s 28m. S-0368 (31m) and S-0613 (82m) bracket this work, and it adds an ADR and five design and docs edits.
- Cost of delay: no value yet. TH-1403 asks for the inputs.

### Assumptions

1. The operator accepts the fix above when finalizing the draft. If not, T-3863 is where the decision changes. The alternative is to refuse every shell write outside the temporary folder whatever `files` names. I did not take it because the analyzer's `files` already allows its report folder.
2. A relative path is taken from the project's root and a variable is not expanded, as ADR-0141 has it. So a `cd` before a relative write is judged from the root, and a role writes temporary files by absolute path.
3. `design/adrs/` stays a folder touch on the story, because the ADR's file name is known only when `flai adr new` runs.
4. No `after`. S-0919 and S-0913 change other parts of `flai/internal/guard/`, and a trial merge judges any shared file.

### Noticed while planning

My start prompt said S-0920 was being planned again because the operator wrote on "asked". No thread by that name exists. `flai plan --candidates` lists S-0920 as a backlog story without a plan. So I planned it from the start. The planner's start template seems to render `.AskedOn` as the literal word `asked` when there is no thread. That may be worth an issue.

### 2026-12-09T05:11:25Z planner-S-0920
Replanned on the orchestrator's request. Nothing in the plan changes.

- The replan's cause was an `edited touches` change on S-0920. That change was this planner's own touches write at 05:07, recorded under the git user `system-flow`. No operator entry or edit has come since the plan.
- The tasks, layers, and touches stand as in the table above. T-3863, T-3869, T-3873, and T-3877 were revisited, and none needed a change.
- The forecast stays at 45m. `flai forecast` now gives 30m and delivery 13:12Z, because the queue moved. The delivery is now 2026-12-09T13:27Z. The Notes' forecast line now gives the figures instead of a forward reference.
- The cost of delay still waits on TH-1403.

Noticed: the start prompt again named a thread that does not exist, this time "edited touches by system-flow". The orchestrator seems to read the planner's own edit as the operator's word. A story re-plans itself each time its planner writes its touches.

### 2026-12-09T05:13:34Z orchestrator
Approved. The tasks, touches, and figures fit S-0920. Running ADR-0141's `written` on every role's own shell line, judged by `held.edit`, removes the cause I-0443 names. A new ADR refining ADR-0141 comes first. T-3873 and T-3877 share no path and run together. The forecast of 45m comes from flai. The cost of delay input is set: alex set `time_lost_per_cycle: 4m`, and the value is 10 USD a week (TH-1403).

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:00Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
