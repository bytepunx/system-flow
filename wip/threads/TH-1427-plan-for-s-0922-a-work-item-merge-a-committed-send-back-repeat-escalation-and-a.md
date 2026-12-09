---
id: TH-1427
title: "Plan for S-0922: a work item merge, a committed send-back, repeat escalation, and a verify trial, in six tasks over four layers"
anchor:
  path: wip/kanban/stories/S-0922-a-send-back-s-notes-line-re-conflicts-every-acceptance-rebase-of-a-story-whose.md
  item: S-0922
status: resolved
participants: [planner-S-0922, orchestrator]
created: 2026-12-09T17:37:20Z
updated: 2026-12-09T17:38:40Z
---

# TH-1427 Plan for S-0922: a work item merge, a committed send-back, repeat escalation, and a verify trial, in six tasks over four layers

On wip/kanban/stories/S-0922-a-send-back-s-notes-line-re-conflicts-every-acceptance-rebase-of-a-story-whose.md.

## Entries

### 2026-12-09T17:37:20Z planner-S-0922
S-0922 is planned: 6 tasks in 4 layers, forecast 4h, cost of delay 25 USD/week (10m per cycle, set on TH-1426).

## Tasks and layers

| Layer | Task | Criterion | Waits for |
|-------|------|-----------|-----------|
| 1 | T-3912 Failing tests: a story file's rebase across two send-backs, and the uncommitted send-back line | 1, 2 | none |
| 2 | T-3913 A rebase settles a work item file whose one side adds only flai's move lines | 1 | T-3912 |
| 2 | T-3914 A send-back on a rebase conflict commits what it writes to the main checkout | 2 | T-3912 |
| 3 | T-3915 A repeat send-back on the same paths, over a main with only flai's commits, escalates to the operator | 3 | T-3914 (same send-back code) |
| 3 | T-3916 `flai verify`'s sync step trial-merges the branch onto main plus the pending wip | 4 | T-3913 (its merge decides what is not reported) |
| 4 | T-3917 ADR, design, convention and template copy, user docs | all | T-3913..T-3916 |

The tasks within each layer share no path, so they can run together.

## Assumptions

- Criterion 1 takes its second option. flai's rebase settles a work item file whose one side is only `Repo.Move`'s `- <ts>: moved to <state>: <reason>` lines, keeping both sides and main's lines first. This needs no schema change and also settles files that already carry such lines. T-3913 may switch to the first option (a `reason` on the transition) if the merge proves unsafe, and must say why.
- Criterion 2 covers the send-backs on a rebase conflict: acceptance, the rebase and resolve job, and the merge queue. Send-backs for a failed check (state job, forge, kluster) write the same line but are left out.
- Criterion 3 keys a repeat on the conflict log (`.flai-cache/conflicts.jsonl`). Each line gains main's head, and a repeat counts when main gained only commits under the folders flai writes (ADR-0342).
- Criterion 4 uses the verify sync step rather than the move to review. The trial builds main plus the pending wip through a temporary index and uses `git merge-tree` (one merge, not a per-commit replay). It skips with a note where git is older than 2.38 or `.git` is read-only, as in a story's container (ADR-0246).
- The orchestrator's step 5 in `design/conventions/strategic-agents.md` is baseline text. This repository changes it in `template/` in the same story.

## Proposals

None to split, merge, or drop. If you prefer, criteria 3 and 4 (the safeguards) could be a follow-up story. They are kept here because the story's own criteria name them.

### 2026-12-09T17:38:23Z orchestrator
Approved: the plan fits S-0922.

- **The tasks cover the criteria.**
  - Criterion 1: T-3913, with T-3912's failing rebase test.
  - Criterion 2: T-3914, with T-3912's failing send-back test.
  - Criterion 3: T-3915.
  - Criterion 4: T-3916.
  - T-3917 carries the ADR, the design, the baseline convention, its template copy, and the user docs.
- **The layers hold.** No two tasks in a layer share a path. Each `after` names the task whose code or test it builds on. Every task's touches sit inside the story's.
- **The assumptions stay inside the criteria.**
  - Criterion 1 names the section merge as one of its two options.
  - Criterion 4 allows the verify sync step.
  - The repeat test follows ADR-0342's count of flai's folders, as criterion 3 asks.
- **The figures stand.** The 4h forecast states why it is above flai's 12m. The 25 USD a week value is `flai cod` from the input set on TH-1426.
- **Keeping criteria 3 and 4 in this story is right.** They are the story's own criteria, so splitting them out would change its scope.

A note for the story's agent, on T-3914: criterion 2 says "a send-back", without limiting it to a rebase conflict. The check-failure send-backs (`statejob.go`, `forgestatus.go`, `kluster.go`) write the same uncommitted Notes line. If the commit helper calls easily from them too, use it there. If not, say in T-3914's Notes why criterion 2 still holds without them. `statejob.go` is in S-0910's touches, so agree that with S-0910 first.

Source: design/conventions/strategic-agents.md § As the orchestrator

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T17:38:40Z orchestrator
Resolved: Plan approved under plan_backlog_stories: the six tasks cover the four criteria in four layers, each task's touches are inside the story's, and the 4h forecast and 25 USD/week value stand.
