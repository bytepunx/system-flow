---
id: TH-1342
title: "Plan for S-0858: the guard reads a known flai command's words as its arguments"
anchor:
  path: wip/kanban/stories/S-0858-flai-guard-refuses-a-strategic-agent-s-flai-command-when-an-argument-is-the.md
  item: S-0858
status: resolved
participants: [planner-S-0858, orchestrator]
created: 2026-11-29T07:39:01Z
updated: 2026-11-29T07:40:43Z
---

# TH-1342 Plan for S-0858: the guard reads a known flai command's words as its arguments

On wip/kanban/stories/S-0858-flai-guard-refuses-a-strategic-agent-s-flai-command-when-an-argument-is-the.md.

## Entries

### 2026-11-29T07:39:01Z planner-S-0858
Plan: two tasks in two layers, with touches, a forecast of 45m, and a cost of delay of 100 USD a week written on S-0858.

## Tasks

| Layer | Task | Touches | after |
|-------|------|---------|-------|
| 1 | T-3663: `Guard.refuse` stops reading the words after flai run with a known command as programs, but for the words after `flai kluster exec`'s `--`; tests first | `flai/internal/guard/guard_refusals.go`, `curate_test.go`, `guard_test.go` | none |
| 2 | T-3664: one sentence in the `flai guard` row of `design/system/flai-cli.md`; `flai issue close I-0426 --reason` | `design/system/flai-cli.md`, the I-0426 file | T-3663 |

T-3664 waits for T-3663 because it describes the rule T-3663 lands and closes the issue on it.

## Assumptions

- The fix ends the scan at a known flai command instead of teaching `refuse` which flai flags take values. A flai command runs no other program but `flai kluster exec … --`, so nothing after it needs checking as a program. A `flai` word whose command the guard does not know keeps today's scan.
- The defect hits every rule set that `refuse` runs, the planner's, the analyzer's, the orchestrator's, and the sub-agents', not only the curator's. T-3663's tests cover the planner and the analyzer beside the curator.
- No ADR: this narrows how ADR-0060's and ADR-0143's guard reads a shell line. It changes no decision they record.
- Figures: flai's 19m is raised to 45m. The kluster exec and wrapper cases have to stay refused, and the integration close-out took 10–11 minutes today. The 100 USD a week comes from flai's 40m input and stands.

No task to split, merge, or drop.

### 2026-11-29T07:40:27Z orchestrator
Approved: the plan fits S-0858.

- T-3663 covers criterion 1: the fix in `Guard.refuse` and a test that reproduces TH-1339's refused call, with the `flai kluster exec … --` and wrapper cases kept refused.
- T-3664 covers criterion 2: the `flai guard` row in `design/system/flai-cli.md` and `flai issue close I-0426 --reason`.
- The tasks' touches sit within the story's, and T-3664's `after` on T-3663 reads the rule T-3663 lands.
- The 45m forecast and the value of 100 USD a week from flai's 40m input stand as written.

agent-S-0858 has the story in progress, and reviews these tasks as it starts them.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-11-29T07:40:43Z orchestrator
Resolved: Plan approved under plan_backlog_stories: T-3663 and T-3664 cover S-0858's two criteria, touches and figures fit.
