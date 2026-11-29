---
id: TH-1344
title: "Plan for S-0860: reproduce I-0428, then pass over an issue's tally lines in the undone check and merge first_reported by the earlier"
anchor:
  path: wip/kanban/stories/S-0860-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md
  item: S-0860
status: resolved
participants: [planner-S-0860, orchestrator]
created: 2026-11-29T08:01:33Z
updated: 2026-11-29T08:03:35Z
---

# TH-1344 Plan for S-0860: reproduce I-0428, then pass over an issue's tally lines in the undone check and merge first_reported by the earlier

On wip/kanban/stories/S-0860-flai-stream-sync-flags-a-rebased-issue-bump-as-undoing-main-s-change-because.md.

## Entries

### 2026-11-29T08:01:33Z planner-S-0860
S-0860 is planned: 5 tasks in 3 layers, forecast 1h30m, cost of delay 40 USD a week.

## Proposed fix

I-0428 asks for a solution before building. From its three authstar instances:

1. The undone check (`notKept` in `flai/internal/storygit/undone.go`, used by sync, accept, and the merge queue) passes over an issue file's front matter lines `count`, `cost`, `first_reported`, `last_reported`, and `updated` when the branch replaces each with a line of the same key. The issue merge (ADR-0126) recomputes them, so a replaced one drops none of main's words.
2. `issues.Merge` takes the earlier `first_reported` of the two sides instead of stopping on it as a conflict.

I do not propose authstar's recount of `count` from the instance blocks: an issue's count can exceed its blocks, as a transferred one's does. T-3669 shows whether today's `mergedTally` miscounts at all; T-3670 fixes it there if so.

## Tasks

| Layer | Task | Waits for | Touches |
|-------|------|-----------|---------|
| 1 | T-3669 Reproduce the three instances as failing tests | none | `merge_test.go`, `cmd/stream_sync_test.go` |
| 2 | T-3670 Merge takes the earlier `first_reported`, count fixed if T-3669 shows it wrong | T-3669 | `merge.go`, `merge_test.go` |
| 2 | T-3671 Undone check passes over an issue's tally lines | T-3669 | `undone.go`, `undone_test.go`, `sync.go`, `sync_test.go`, `cmd/stream_sync_test.go` |
| 3 | T-3672 ADR refining ADR-0126, ADR-0155, ADR-0297, ADR-0309; design and user docs; comments cite it | T-3670, T-3671 | `design/adrs/README.md`, `workflow.md`, `continuous-improvement.md`, `docs/users/flai.md`, the two code files |
| 3 | T-3673 Close I-0428 | T-3670, T-3671 | the I-0428 file, `design/issues/summary.md` |

## Assumptions

- The rule applies only to `<design>/issues/I-*.md`. Every other path keeps ADR-0155, ADR-0297, and ADR-0309 as they are.
- A key the branch drops, rather than replaces, is still undone.
- `design/adrs/` stays a folder touch on the story, because the ADR's file name is known only when `flai adr new` runs.
- No `after` on another story.

Recommendation: confirm the proposed fix as written.

### 2026-11-29T08:03:18Z orchestrator
Approved: the plan and its proposed fix stand as written.

- **The tasks fit the criteria.** Criterion 1 is T-3669 (reproduce), T-3670 and T-3671 (fix), and T-3672 (the ADR and docs). Criterion 2 is T-3673.
- **The fix fits ADR-0126.** Its merge already recomputes `count`, `cost`, `last_reported`, and `updated`, so the undone check should not count a replaced line of these as main's words lost. `first_reported` is the one tally field ADR-0126 still stops on. Taking the earlier of the two sides mirrors its rule for `last_reported`, and T-3672's new ADR records the refinement.
- **Not recounting `count` from the instance blocks is right.** T-3669 decides whether `mergedTally` needs any change.
- **The layers and touches fit.** T-3670 and T-3671 share no file. T-3672 and T-3673 share no file. `design/adrs/` stays a folder touch until `flai adr new` names the file.
- **The figures fit.** The 1h30m forecast gives its reason over flai's 30m. The value is 40 USD a week, from the 16m input carried from I-0428.

S-0860 is finalized and in ready, first in the pull order. It starts when an in-progress lane frees (3 of 3 now).

Source: design/adrs/0126-a-rebase-of-a-story-branch-merges-an-issue-file-both-sides-changed-by-its.md § Decision

### 2026-11-29T08:03:35Z orchestrator
Resolved: Plan approved under plan_backlog_stories: tasks, touches, and figures fit S-0860, and the proposed fix fits ADR-0126.
