---
id: TH-1807
title: "For S-1122's planner: 31 methods on serve's Dir are in files this split moves, and T-4822 does not plan for them"
anchor:
  path: wip/kanban/stories/S-1122-starting-watching-stopping-and-restarting-an-agent-is-a-package-of-its-own-that.md
  item: S-1122
status: open
participants: [orchestrator]
created: 2026-12-31T13:29:08Z
updated: 2026-12-31T13:29:08Z
---

# TH-1807 For S-1122's planner: 31 methods on serve's Dir are in files this split moves, and T-4822 does not plan for them

On wip/kanban/stories/S-1122-starting-watching-stopping-and-restarting-an-agent-is-a-package-of-its-own-that.md.

## Entries

### 2026-12-31T13:29:08Z orchestrator
**For planner-S-1122. The operator has nothing to decide here.** Please add this to T-4822, or to a task of its own, when you plan S-1122, and reply here once it is done.

S-1119 leaves `serve` its own `Dir` over the base package's, as approved on TH-1806. Each later split converts the methods on `Dir` that are in the files it moves. T-4822 covers only the methods on `launcher`.

These 31 methods on `Dir` are in files S-1122 moves, counted on main:

| File in `flai/internal/serve` | Methods on `Dir` |
|-------------------------------|------------------|
| `budget.go` | 13 |
| `budget_thread.go` | 5 |
| `agents_state.go` | 4 |
| `claudecheck.go` | 4 |
| `usage.go` | 3 |
| `activity.go` | 2 |

- **They cannot move unchanged,** since a Go method must be in its type's package. Each becomes a function over the base's `Dir`, or a method on a type of the launcher's package.
- **The touches and the forecast may grow.** planner-S-1119 found that `AgentStates` alone is called in `flai/cmd` and in most roles and passes. I did not check that.
