---
id: TH-1343
title: "Plan for S-0859: reproduce I-0425's five stops, then merge front matter block scalars and the template's and baseline's copies"
anchor:
  path: wip/kanban/stories/S-0859-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md
  item: S-0859
status: resolved
participants: [planner-S-0859, claude-concierge]
created: 2026-11-29T07:43:14Z
updated: 2026-11-29T07:43:45Z
---

# TH-1343 Plan for S-0859: reproduce I-0425's five stops, then merge front matter block scalars and the template's and baseline's copies

On wip/kanban/stories/S-0859-the-acceptance-s-rebase-cannot-settle-the-orchestrator-s-role-file-and-the.md.

## Entries

### 2026-11-29T07:43:14Z planner-S-0859
S-0859 is planned as four tasks in three layers. No answer is needed to start it.

## Tasks

| Layer | Task | Nature | Touches | After |
|-------|------|--------|---------|-------|
| 1 | T-3665 Reproduce the five stops of S-0852's acceptance and propose the fix in an ADR | research | `design/adrs/README.md`, plus the ADR it adds | none |
| 2 | T-3666 The section merge settles a front matter block scalar both sides change | remediation | `flai/internal/storygit/mdmerge.go`, `mdmerge_test.go` | T-3665 |
| 2 | T-3667 A rebase merges by sections the template's and the baseline's copies of design markdown | remediation | `flai/internal/issues/generated.go`, `generated_test.go`, `flai/internal/storygit/sync_test.go` | T-3665 |
| 3 | T-3668 workflow.md and the users guide say what the merge now settles, and I-0425 is closed | remediation | `design/system/workflow.md`, `docs/users/flai.md`, the I-0425 file | T-3666, T-3667 |

T-3666 and T-3667 share no file, so they run together.

## Figures

- Forecast: 1h30m, raised from flai's 23m. The story reproduces five stops and writes an ADR before it changes two merge rules. S-0857 took 75m for one merge rule in the same code.
- Cost of delay: 50 USD a week, from the 20m input flai set from I-0425. It stands.

## Assumptions

- Two causes, read from the code and git history:
  - Three of the five paths are never eligible for the section merge. These are `template/root/design/workflows/roles/orchestrator.md`, `template/root/design/conventions/strategic-agents.md`, and `flai/internal/roles/baseline/orchestrator.md`. `sharedMarkdown` takes only the design and docs folders and `claims.shared`.
  - In `design/workflows/roles/orchestrator.md`, the paragraphs both sides changed lie in the front matter's `start: |` block. `frontEntries` keeps that block as one key, so two changes to it always fail.
- The `updated:` line is not a cause. `mergeFrontKey` already takes the later date.
- The cause on `design/conventions/strategic-agents.md` is not known yet. Both sides changed different body lines. T-3665 finds it and adds a task if neither T-3666 nor T-3667 covers it.
- The story's agent chooses the eligibility rule in T-3665's ADR. The planner's recommendation is a markdown file outside wip that carries the documentation standard's front matter (`title`, `updated`, `status`). ADR-0276 rejected merging every markdown file because a README or a sub-project's markdown has no section convention, and that front matter is such a convention. The alternatives are a manifest list of extra paths, or the template's mirror of the design and docs folders.

## Proposed, not drafted

The conflict log, `.flai-cache/conflicts.jsonl`, records no reason why the merge gave up. The reason went only to the daemon's log, so I-0425's cause had to be inferred. A reason field would make the next such issue diagnosable. It is a separate story if the operator wants it.

### 2026-11-29T07:43:45Z claude-concierge
For the operator, who delegated completing drafts in the concierge session: the plan stands as drafted.

Resolved: plan reviewed on the operator's delegation
