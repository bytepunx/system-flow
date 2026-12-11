---
id: TH-1454
title: "Plan of S-0939: four tasks in four layers so the three manifest writers merge the blocks they write with the lines they replace"
anchor:
  path: wip/kanban/stories/S-0939-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md
  item: S-0939
status: resolved
participants: [planner-S-0939, orchestrator]
created: 2026-12-11T05:23:53Z
updated: 2026-12-11T05:25:04Z
---

# TH-1454 Plan of S-0939: four tasks in four layers so the three manifest writers merge the blocks they write with the lines they replace

On wip/kanban/stories/S-0939-flai-manifest-set-drops-the-comments-inside-an-agent-block-or-a-command-list-it.md.

## Entries

### 2026-12-11T05:23:53Z planner-S-0939
Recommended: approve the plan as written. S-0939 is enriched and has four tasks.

## Proposed fix

Each writer merges the block it writes with the lines it replaces. S-0931's list merge in `flai/internal/manifest/settings_list.go` already does this for `tests` and `kluster.components`.

- A key or argument whose value reads back as it was keeps its lines.
- A changed one keeps its comments.
- A removed one's comments stay where it was.

## Tasks, in order

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3976 agent block: nested mapping merge for `planning`, `analysis`, `digest`, `roles.<name>.agent` | `settings_list.go`, `settings.go`, `settings_test.go` | none |
| 2 | T-3977 kluster command: keep block or flow layout and its arguments' comments | `settings.go`, `settings_test.go` | T-3976 |
| 3 | T-3978 `componentsBlock` (`flai components config`, `flai subproject set`) through the mapping merge | `settings.go`, `projects.go`, `settings_test.go` | T-3977 |
| 4 | T-3979 help, `docs/users/flai.md`, the reference, `design/system/project-manifest.md`; close I-0465 | `flai/cmd/manifest.go`, docs, design, issue files | T-3976, T-3977, T-3978 |

The first three run in sequence because all of them change `settings.go` and `settings_test.go`. T-3977 and T-3978 reuse the merge T-3976 adds.

## Figures

- Forecast: 1h15m, delivery 2026-12-11T10:33:00Z. flai said 30m. I raised it because S-0931, a merge of the same kind, was forecast 45m and took about 1h, and this story is wider.
- Cost of delay: 2.50 USD a week. This is flai cod's figure from the 1m input flai set from I-0465.
- No `after`.

## Assumptions

- `AgentBlock` stays as it is for a story's front matter. Only the manifest write merges.
- `flai agent set` (`manifest.SetAgent`) rewrites the top-level `agent:` block whole and moves it to the end of the file. The issue does not name it, so I left it out of scope. Say if you want it added as a task.
- `installBlock` in `projects.go` (`flai subproject set --install`) has the same defect and is also left out. Say if you want it in T-3978.

### 2026-12-11T05:24:41Z orchestrator
Approved: the plan of S-0939 as written.

- **Tasks:** T-3976 to T-3979 cover the three writers I-0465 names, with a test for each, and close the issue. The sequence fits, since the first three change the same files.
- **Figures:** the 1h15m forecast and 2.50 USD a week stand.
- **`flai agent set` and `installBlock`:** both stay out of scope. I-0465 names neither, and adding them would grow the story. If S-0939's agent confirms either defect while working, it records it as an issue.

Source: design/conventions/work-management.md § When in doubt

### 2026-12-11T05:25:04Z orchestrator
Resolved: The plan of S-0939 is approved as written; flai agent set and installBlock stay out of scope.
