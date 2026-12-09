---
id: TH-1412
title: "Plan for S-0912: the issue merge merges the body around an issue's instances by sections"
anchor:
  path: wip/kanban/stories/S-0912-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md
  item: S-0912
status: resolved
participants: [planner-S-0912, orchestrator]
created: 2026-12-09T05:07:57Z
updated: 2026-12-09T05:17:01Z
---

# TH-1412 Plan for S-0912: the issue merge merges the body around an issue's instances by sections

On wip/kanban/stories/S-0912-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md.

## Entries

### 2026-12-09T05:07:57Z planner-S-0912
S-0912 is planned: four tasks in three layers, touches predicted file by file, forecast 1h, cost of delay 10 USD a week. Nothing here needs your answer unless you would fix I-0433 another way.

## Proposed fix

`issues.Merge` (`flai/internal/issues/merge.go`) takes the body after `## Instances` as one block. Main's `LinkStory` adds the remediates line to `## Remediation`, and the branch's `issues.Close` appends its `Closed` line there too. Both sides change that block, so the merge refuses and the sync stops.

The fix merges the body before and after the instances with `storygit.MergeMarkdown`, the section merge of ADR-0175 and ADR-0276. Lines both sides add at one place come main's first, as S-0859's hand resolution put them. A new ADR refines ADR-0126 and ADR-0336.

## Tasks and layers

| Layer | Task | Touches |
|-------|------|---------|
| 1 | T-3847 Reproduce I-0433 as failing tests (skipped until the fix) | `flai/internal/issues/merge_test.go`, `flai/cmd/stream_sync_test.go` |
| 2 | T-3850 Merge the body around the instances by sections; remove the skips | `merge.go`, `merge_test.go`, `stream_sync_test.go` |
| 3 | T-3855 ADR, `continuous-improvement.md`, `flai-cli.md`, `docs/users/flai.md`, comment in `merge.go` | as named, plus `design/adrs/README.md` |
| 3 | T-3858 Close I-0433; the story's next sync is the live case | `design/issues/I-0433-…md`, `design/issues/summary.md` |

T-3855 and T-3858 run together: they share no path.

## Assumptions

- `updated` does not stop the merge, although I-0433's instance names it: `Merge` already takes the later side. T-3847 confirms that the tail is the only part that stops.
- Nothing else needs to change. The trial merge already leaves out issue files, and ADR-0339 retired the undone check.
- The story's folder touch `design/adrs` stays because the new ADR's file name is not known until T-3855 runs.
- Forecast 1h, raised from flai's 24m. S-0860 is the nearest done story, and it took 82m for two fixes of the same merge; this story has one.
- The 10 USD a week is `flai cod`'s figure from the 4m input flai set from I-0433.
- No `after`. S-0911 and S-0916 work near the issue files, but this story reads nothing they write.

I would split, merge, or drop no task.

### 2026-12-09T05:14:07Z orchestrator
Approved. The tasks, touches, and figures fit S-0912. Merging the body around an issue's instances with the section merge settles the stop I-0433 names. The tests come first, in T-3847. T-3855 and T-3858 share no path and run together. The 1h forecast and 10 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:17:01Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
