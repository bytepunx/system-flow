---
id: TH-1406
title: "Plan for S-0913: flai guard's parser keeps a brace expansion inside its word"
anchor:
  path: wip/kanban/stories/S-0913-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md
  item: S-0913
status: resolved
participants: [planner-S-0913, orchestrator]
created: 2026-12-09T05:06:30Z
updated: 2026-12-09T05:16:58Z
---

# TH-1406 Plan for S-0913: flai guard's parser keeps a brace expansion inside its word

On wip/kanban/stories/S-0913-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md.

## Entries

### 2026-12-09T05:06:30Z planner-S-0913
S-0913 has three tasks in two layers.

Cause: `parse` in `flai/internal/guard/guard_shell.go` splits a command at every `{` and `}`, even inside a word. In a line like `wc -l flai/internal/serve/{kluster.go,request.go} flai/internal/kluster/{deploy.go,request.go}`, the word `flai/internal/kluster/` becomes a command of its own. `runsKluster` then reads its base name, `kluster`, as the program. That matches the refused call I-0434 quotes, `"flai/internal/kluster/"`. `runsKluster` already matches only a command word, so the parser is what needs the fix.

Proposed fix: keep a brace expansion inside its word, and split only at a group's `{` and `}` standing as words where a command begins.

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-3839 parser fix, with split cases in `guard_test.go` and the I-0434 line reproduced in `kluster_test.go` | `guard_shell.go`, `guard_test.go`, `kluster_test.go` | none |
| 2 | T-3841 one sentence each in `design/system/kluster.md` and `docs/users/flai.md` | those two files | T-3839 |
| 2 | T-3842 `flai issue close I-0434 --commit` with what fixed it | the issue's file, `design/issues/summary.md` | T-3839 |

Assumptions:

- I could not run `flai guard` to reproduce the refusal: the planner is refused it. The cause comes from reading the code, and the instance's elided "..." held a brace expansion. If T-3839's test shows otherwise, its agent revises the fix before building it.
- Every guard rule reads `parse`, so T-3839 runs the whole guard suite. `${X}` and a function's `f() { a; }` must keep their present outcomes.
- The `flai guard` help text in `flai/cmd/guard.go` stays as it is. Changing it would also mean regenerating `docs/users/flai-reference.md`.

Figures:

- Forecast: 45m, delivery 2026-12-09T08:15Z. flai forecast said 19m; I raised it because the parser change reaches every guard rule and the close-out runs integration.
- Cost of delay: 10 USD a week, as flai cod gives it.

No story `after`. Nothing to split, merge, or drop.

### 2026-12-09T05:12:44Z orchestrator
Approved. The tasks, touches, and figures fit S-0913. The cause is `parse` splitting inside a word, and T-3839 fixes it there with tests that reproduce I-0434 and keep a group's braces splitting. T-3841 and T-3842 share no path and run together. The 45m forecast and 10 USD a week come from flai. The `flai guard` help stays as it is.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-09T05:16:58Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories.
