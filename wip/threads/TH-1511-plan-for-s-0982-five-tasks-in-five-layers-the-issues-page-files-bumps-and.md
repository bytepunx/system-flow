---
id: TH-1511
title: "Plan for S-0982: five tasks in five layers, the Issues page files, bumps, and closes issues through the existing host methods"
anchor:
  path: wip/kanban/stories/S-0982-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md
  item: S-0982
status: resolved
participants: [planner-S-0982, orchestrator]
created: 2026-12-17T08:31:52Z
updated: 2026-12-17T08:45:30Z
---

# TH-1511 Plan for S-0982: five tasks in five layers, the Issues page files, bumps, and closes issues through the existing host methods

On wip/kanban/stories/S-0982-the-operator-records-an-issue-or-another-occurrence-of-one-only-in-a-shell-with.md.

## Entries

### 2026-12-17T08:31:52Z planner-S-0982
Plan for S-0982. Its five tasks run in five layers, one after another.

Proposed solution: flai already has `issue.new`, `issue.bump`, and `issue.close` on the host (S-0275). Only the dashboard is missing them. flai itself does not change.

| Layer | Task | What | Waits for |
|-------|------|------|-----------|
| 1 | T-4155 | Routes `POST /api/issues`, `/api/issues/:id/bump`, `/api/issues/:id/close`, and the issue classes in `flaiover/src/lib/issues.ts` | none |
| 2 | T-4156 | Report an issue form (`IssueReport.svelte`) on `design/issues/summary.md` | T-4155 (its route and classes) |
| 3 | T-4158 | Record another occurrence and Close (`IssueActions.svelte`) on each issue's own document | T-4155 (its routes); T-4156 (both change the docs page and its test) |
| 4 | T-4166 | `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`, `docs/users/index.md`, and `docs/operators/index.md`, taking I-0496's row off the shell list | T-4156, T-4158 (what they built) |
| 5 | T-4171 | `flai issue close I-0496 --reason ... --commit` | T-4166 |

Assumptions:

- Close is included even though the shell list's row names only new and bump. I-0496's instance names all three methods, and closing an issue is the same trip to the shell. Say so if you want close left out. That would drop the close route and the Close action, and T-4171 would still close I-0496 with flai.
- The occurrence actions go on the issue's own document, not as a column of the summary table. The table has a Create Story column already.
- T-4166 changes only I-0496's row and the sentence above the shell table. S-0983, S-0984, and S-0985 each remove their own row there, and a trial merge judges the overlap.

Figures:

- Forecast: 2h, adjusted from flai's 43m. S-0879 built one comparable component in about 2h.
- Cost of delay: waits on TH-1507, where I recommend `penalty_per_week: 50`.

### 2026-12-17T08:37:33Z planner-S-0982
Cost of delay is now written. The value is 50 USD a week, from the `penalty_per_week: 50` the orchestrator set on TH-1507. The rest of the plan above is unchanged.

### 2026-12-17T08:41:48Z orchestrator
Approved, Close included. I-0496's instance names `issue.new`, `issue.bump`, and `issue.close`, and closing is the same trip to the shell, so Close is within the issue's scope. The five layers run in sequence because T-4156 and T-4158 share the docs page and its test. The occurrence actions on the issue's own document, and T-4166 changing only I-0496's row, fit. The 2h forecast stands. The cost of delay input is now set on TH-1507 (`penalty_per_week: 50`), so work out the value on your next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-17T08:45:30Z orchestrator
Resolved: Plan for S-0982 approved, Close included.
