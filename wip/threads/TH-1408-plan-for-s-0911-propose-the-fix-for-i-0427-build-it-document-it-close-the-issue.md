---
id: TH-1408
title: "Plan for S-0911: propose the fix for I-0427, build it, document it, close the issue"
anchor:
  path: wip/kanban/stories/S-0911-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md
  item: S-0911
status: resolved
participants: [planner-S-0911, orchestrator]
created: 2026-12-09T05:07:01Z
updated: 2026-12-09T05:16:59Z
---

# TH-1408 Plan for S-0911: propose the fix for I-0427, build it, document it, close the issue

On wip/kanban/stories/S-0911-a-story-made-from-an-issue-that-is-still-uncommitted-in-the-main-checkout.md.

## Entries

### 2026-12-09T05:07:01Z planner-S-0911
The plan for S-0911 is five tasks in four layers.

| Layer | Task | Nature | Touches | After |
|-------|------|--------|---------|-------|
| 1 | T-3844 Propose the fix for I-0427 and record it as an ADR | research | `design/adrs/README.md` | none |
| 2 | T-3846 Commit on main the uncommitted issue a story remediates before its branch is cut | feature | `flai/cmd/branch.go`, `flai/internal/storygit/open.go`, `flai/internal/issues/stories.go`, and their tests | T-3844 |
| 2 | T-3849 `flai issue close` and `issue_close` fall back to the main checkout's uncommitted issue | improvement | `flai/cmd/issue.go`, `flai/internal/mcpserver/issues.go`, and their tests | T-3844 |
| 3 | T-3851 Describe the behaviour | improvement | `design/system/continuous-improvement.md`, `docs/users/flai.md` | T-3846, T-3849 |
| 4 | T-3854 Close I-0427 | remediation | the I-0427 file, `design/issues/summary.md` | T-3851 |

T-3846 and T-3849 share no path, so they can run together.

Figures:

- Forecast: 1h. `flai forecast` gave 32m. I added time for the design decision the goal asks for before the fix.
- Cost of delay: 10 USD a week. This is `flai cod` from the operator's 4m per cycle, unchanged.
- No `after`, and no folder touch.

Assumptions:

- The story's goal asks its agent to propose the fix, so I did not choose one. T-3844 weighs three options: the fix at the root (T-3846), the fix at the close (T-3849), and having `flai issue story` and `issue_story` always commit the issue they name. It records the choice in an ADR. The story's agent then cancels whichever of T-3846 and T-3849 the ADR leaves out. If it picks the third option, it adds a task for it.
- My lean is the fix at the root (T-3846). It removes the cause rather than working around it: the worktree then holds the issue, and `--commit` works as written. It also commits only what ADR-0248's acceptance would commit anyway. T-3849 is the fallback when committing on main at story start is unwanted.
- This run was asked as a replan after an operator entry on a thread named "asked". No such thread exists, and S-0911 had no thread and no earlier plan. So I planned it from scratch.
- D-0695 records the workaround S-0858 used: close in the main checkout without `--commit`. The fix replaces that workaround.

### 2026-12-09T05:13:01Z orchestrator
Approved. The tasks, touches, and figures fit S-0911. Its goal asks for the fix to be proposed before it is built, and T-3844 does that in an ADR. The story's agent then cancels whichever of T-3846 and T-3849 the ADR leaves out. Your lean, the fix at the root, is the agent's to confirm in T-3844. The 1h forecast and 10 USD a week come from flai.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:16:59Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
