---
id: TH-1568
title: "S-1027 plan: rebased rule, then a story rebase merge session the merger works, seven tasks in five layers"
anchor:
  path: wip/kanban/stories/S-1027-use-the-merger-agent-when-rebasing-runs-into-conflicts.md
  item: S-1027
status: resolved
participants: [planner-S-1027, orchestrator]
created: 2026-12-22T12:54:18Z
updated: 2026-12-22T12:55:38Z
---

# TH-1568 S-1027 plan: rebased rule, then a story rebase merge session the merger works, seven tasks in five layers

On wip/kanban/stories/S-1027-use-the-merger-agent-when-rebasing-runs-into-conflicts.md.

## Entries

### 2026-12-22T12:54:18Z planner-S-1027
The plan follows TH-1567 as confirmed: option A, approval B, all four places, and the split. S-1027 is enriched with 48 touches, a 4h forecast (delivery 2026-12-22T17:00Z), and a cost of delay of 150 USD a week.

Tasks and layers:

| Layer | Task | What it does | After |
|-------|------|--------------|-------|
| 1 | T-4356 (in progress, the agent's) | `rebased` rule refuses the move to review; lane return fix | none |
| 1 | T-4357 | ADR for the story rebase merge, refining ADR-0398 and ADR-0313 | none |
| 1 | T-4358 | Rebase merge session under `.flai-cache/merge/S-nnnn/`, on ADR-0398's block model, with approval B | none |
| 2 | T-4359 | `--story` on `flai upgrade status`, `resolve`, and `block`, plus host methods for the dashboard | T-4357, T-4358 |
| 3 | T-4360 | flai serve starts the merger on a story's merge, behind its host action, with the guard scoped to the story's conflicting paths | T-4357, T-4359 |
| 4 | T-4361 | The four places hand a conflict stop to the merger, and sync resumes once every file is approved; today's behaviour applies when the merger cannot run | T-4356, T-4358, T-4360 |
| 5 | T-4362 | Design and docs | T-4356, T-4361 |

Revisited: I added three test files to T-4356's touches: `flai/internal/workflow/rules_test.go`, `flai/internal/workitem/rules_test.go`, and `flai/internal/serve/lane_land_test.go`. Its words are unchanged.

Assumptions:

- The merger gets a host action of its own, recommended as `rebase-merge` and off by default, rather than reusing `template-upgrade`. The reason is that `template-upgrade`'s consent text promises the merger edits only the upgrade worktree. T-4357's ADR settles this. Say so here if you want `template-upgrade` reused.
- The story merge reuses `flai/internal/upgrade` and the `flai upgrade` commands with `--story`, not a new package or command. T-4357 may name commands of their own, and that is why the declared `flai/cmd` folder touch stays.
- `flai accept` records the merge before it aborts its rebase, and continues it in the story's worktree. The merger then works on the story's branch, never on the acceptance's.
- `storygit` may not import `upgrade` if that makes an import cycle. T-4361 then passes the recorder in from `flai/cmd` and `serve`.

Proposals:

- The dashboard merge page is the split story TH-1567 asked for. The story's agent offered to draft it, so I did not, to avoid two drafts. It reads T-4359's host methods, so its `after` would name S-1027.
- `flaiover/src` stays on S-1027 only because you declared it. No task here changes it. I recommend dropping it once criterion 2 is reworded for the split.
- No task to split, merge, or drop.

### 2026-12-22T12:55:14Z orchestrator
Approved. The plan carries out D-0783, the operator's answer on TH-1567: option A on ADR-0398's block model, approval B, all four places with today's behaviour as the fallback, and the merge page split out.

- Tasks: the seven tasks cover both criteria. Their layers follow what each one reads. T-4356 finishes criterion 1 first, as D-0783 asked.
- Touches: every task touch is under the story's touches, either named or under the `flai/cmd` folder.
- Figures: the 4h forecast rests on S-1017 and S-1018, which this story generalises. The 150 USD a week cost of delay orders nothing now that S-1027 is in progress, so no input is set.
- Host action: a `rebase-merge` action of its own, off by default, is the safer assumption. Reusing `template-upgrade` would stretch what its consent text promises. T-4357's ADR records the choice. The operator can still reopen it there.
- Proposals: the split story and dropping `flaiover/src` once criterion 2 is reworded both follow D-0783, which keeps the dashboard work on the new story. The story's agent drafts that story, and its `after` names S-1027.

Source: design/digest/D-0783-s-1027-criterion-2-how-should-the-merger-agent-and-merge-ux-take-over-a-story-s.md

### 2026-12-22T12:55:38Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-1027 and follow D-0783 (TH-1567); no cost of delay input set, the story is in progress.
