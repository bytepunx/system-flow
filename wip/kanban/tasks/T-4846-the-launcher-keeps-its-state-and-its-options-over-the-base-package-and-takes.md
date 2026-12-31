---
id: T-4846
type: task
nature: improvement
title: The launcher keeps its state and its options over the base package, and takes nothing of serve's own Dir or Options
status: backlog
parent: S-1122
owner: alex
created: 2026-12-31T13:52:50Z
updated: 2026-12-31T13:54:13Z
transitions: []
stream: S-1122
tags: [cli]
touches: [flai/internal/serve/activity.go, flai/internal/serve/activity_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_state.go, flai/internal/serve/agents_test.go, flai/internal/serve/analyze.go, flai/internal/serve/base.go, flai/internal/serve/budget.go, flai/internal/serve/budget_test.go, flai/internal/serve/budget_thread.go, flai/internal/serve/budget_thread_test.go, flai/internal/serve/checks_thread.go, flai/internal/serve/claudecheck.go, flai/internal/serve/claudecheck_test.go, flai/internal/serve/commit.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/curate.go, flai/internal/serve/imagejob.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/merger.go, flai/internal/serve/notify.go, flai/internal/serve/orchestrate.go, flai/internal/serve/plan.go, flai/internal/serve/refused_thread.go, flai/internal/serve/reply_read_test.go, flai/internal/serve/restart.go, flai/internal/serve/restart_test.go, flai/internal/serve/role.go, flai/internal/serve/serve.go, flai/internal/serve/start.go, flai/internal/serve/start_test.go, flai/internal/serve/stop.go, flai/internal/serve/stop_test.go, flai/internal/serve/usage.go, flai/internal/serve/usage_test.go]
after: [T-4822]
---
# T-4846 The launcher keeps its state and its options over the base package, and takes nothing of serve's own Dir or Options

## Work

Criterion 1, made ready inside `serve`. It waits for T-4822, which settles what the launcher offers, and changes the same files.

S-1119 leaves `serve` a `Dir` of its own over the base package's. 31 methods on it are in files this story moves, and a Go method cannot leave its type's package. Turn each into a function over the base's `Dir`, or into a method on a type of the launcher's own:

| File | Methods on `Dir` |
|------|------------------|
| `budget.go` | 13 |
| `budget_thread.go` | 5 |
| `agents_state.go` | 4 |
| `claudecheck.go` | 4 |
| `usage.go` | 3 |
| `activity.go` | 2 |

Keep a one-line method on `serve`'s `Dir`, in `base.go`, for each one that `flai/cmd` or a file that stays calls, such as `AgentStates` and `Budgets`. Those callers then stay as they are.

Do the same for the options. `newLauncher`, `Start`, `Stop`, `Restart`, `Commit`, and the Claude Code check take the whole `Options` of `serve`. Give the launcher options of its own with only what it reads, and have `serve` fill them in one place. What it uses of the host's upkeep becomes an interface or a function there: the image jobs, the image check, and the sending of a budget notice.

Move no file yet.

## Done when

- No file this story moves declares a method on `serve`'s `Dir`, or names it, `Options`, or `imageJobRunner`.
- The files under flai serve's state folder keep their names and their content.
- Tests cover a start with no image jobs given, which is refused as today, a budget file that does not parse, and a notice with no channel.
- The tests of `./internal/serve`, `./cmd`, and `./internal/mcpserver` pass, those that need real git too. No assertion changed.

## Notes

Written by planner-S-1122 on 2026-12-31, from a scan of the names each file uses. Nothing was compiled.

- **Who calls the 31.** Outside the files that move, 17 source files and 16 test files of `serve` do, `AgentStates` and `updateAgent` most. In `flai/cmd` it is `AgentStates`, `Budgets`, `ClearBudgets`, and `LoggedStories`.
- **The roles' files in the touches** reach the state through the launcher, not through `Options`, so the one-line methods do not cover them.
- **`mcpbind.go` goes with the launcher.** `container.go` is the only file of `serve` that calls it, and it calls back `dockerSaid` in `container.go`. `flai/cmd/serve_mcp.go` calls `ResolveMCPBinds`.
- **The notice's type.** `BudgetNotice` and `BudgetHref` are in `notify.go`, which stays. The launcher writes the notice, so the type goes to the launcher and `notify.go` sends it.
- **What the launcher reads of `Options`:** `Dir`, `Agent`, `Host.Record`, `Logger`, `Now`, `Git`, `Workflow`, `Notify`, `Checks`, `StopGrace`, and the two unexported fields for images. Scan again, since S-1119 to S-1121 land first.
