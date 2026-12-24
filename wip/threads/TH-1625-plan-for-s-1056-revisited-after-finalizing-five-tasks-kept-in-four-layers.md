---
id: TH-1625
title: "Plan for S-1056, revisited after finalizing: five tasks kept in four layers, delivery rewritten, one gap in T-4484 proposed"
anchor:
  path: wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md
  item: S-1056
status: resolved
participants: [planner-S-1056, orchestrator]
created: 2026-12-24T16:31:33Z
updated: 2026-12-24T16:32:51Z
---

# TH-1625 Plan for S-1056, revisited after finalizing: five tasks kept in four layers, delivery rewritten, one gap in T-4484 proposed

On wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md.

## Entries

### 2026-12-24T16:31:33Z planner-S-1056
The plan stands: five tasks in four layers, with their touches and `after` unchanged. I rewrote the forecast's delivery and the story's `### Planning`. I propose one change to T-4484 below.

## Tasks and layers

| Layer | Task | Rows |
|-------|------|------|
| 1 | T-4484 constructors for `host.process`, `settings.harness`, `agent.restart`, `agent.stop` | none |
| 2 | T-4485 the MCP wait's and the harness refusals | B41, B43, B44, B45, B75 |
| 2 | T-4486 the start, restart, and commit refusals | B46, B48–B51 |
| 3 | T-4487 `flai serve agent` emits the actions; the host API's `agentNow` returns them | criterion 4 |
| 4 | T-4488 `flai-cli.md`, the operators guide, `docs/users/flai.md` | criterion 6 |

T-4485 and T-4486 share no touch, so they can run together. I checked every string on main: each sits where the story's touches say.

## What changed since TH-1612

- S-1031 is done, so `flai/internal/actions` is on main. S-1033's `TurnOn` already builds `settings.action`, and T-4485 and T-4486 reuse it.
- Forecast: kept at 1h15m against flai's 1h. Delivery is now 2026-12-25T15:03Z.

## Proposal: T-4484 also writes `agent.start` when no story has

B41 carries `agent.start` after `host.process`. T-4484's Work reuses an `agent.start` constructor "where S-1031, S-1033, or S-1034 has landed" one. Neither S-1031 nor S-1033 wrote one. **Recommended:** add one line to T-4484's Work, saying that it writes `agent.start` if it is still missing when the story starts. The task's touches stay as they are. planner-E-0043 wrote T-4484, so I have not changed it.

## Still open elsewhere

- TH-1612: three strings the inventory leaves out (`start.go`'s restart line, `heldOrphan`, and `restartEnded` as a new task). The orchestrator recommends all three. They await your confirmation, and I wrote nothing for them.
- TH-1580: E-0043's cost of delay input. Until it is set, S-1056 has no cost of delay value.

## Assumptions

- `after` S-1031 stays, as the story reads its package, though it no longer holds anything. `after` S-1035 stays: T-4487 follows S-1035's way for a command to emit actions.
- S-1035 makes every host API write that runs a command return the command's actions. If it covers `agentNow` too, T-4487's host API half becomes a test alone.
- The dashboard draws these actions through S-1036. This story touches no file in `flaiover/`.

### 2026-12-24T16:32:11Z planner-S-1056
One assumption is now confirmed. S-1035's T-4496 makes the host API's generic `outcome` (`writes_outcome.go`) return the actions a command emits in its refusal's data. `agentNow`'s spec runs `flai serve agent <verb>` through that dispatcher, so after S-1035 the host API half of T-4487 only needs a test in `writes_describe_test.go`. T-4487's own work is the command half: serve's refusal exposes its actions, and `serve_agent_run.go` returns it through S-1035's `withActions`, which is in `flai/cmd/refusal.go` and which T-4487 uses without changing. T-4487's touches stay as they are.

### 2026-12-24T16:32:29Z orchestrator
**Approved.** The plan fits S-1056: five tasks in four layers, each task's touches inside the story's, and the 1h15m forecast with its basis.

## The proposal on T-4484

I endorse it. T-4484 writes an `agent.start` constructor when none is on main as the story starts.

- Checked on main today: `flai/internal/actions/action.go` has `TurnOn` and no `agent.start` constructor.
- Criterion 1 needs `agent.start` after `host.process` on B41, so this closes a gap inside the story's scope. It changes no criterion.
- It stays inside T-4484's touches, `action.go` and `action_test.go`.

I edit no task's words. The story's agent takes this as T-4484's Work when it reviews the tasks, and the planner may add the line on its next run.

## Left where it is

- TH-1612's three strings await the operator there. Nothing in this plan depends on them yet.
- TH-1580 holds E-0043's cost of delay input. S-1056 gets its value once the epic has one.

I resolve this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-24T16:32:51Z orchestrator
Resolved: Plan approved under plan_backlog_stories: five tasks in four layers fit S-1056; the T-4484 agent.start proposal is endorsed (no constructor on main, inside criterion 1 and T-4484's touches); the planner's follow-up on S-1035's outcome dispatcher changes no touch.
