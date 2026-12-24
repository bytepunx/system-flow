---
id: TH-1594
title: "Plan for S-1047, revisited: three tasks in two layers hold, forecast stays 1h30m, cost of delay waits on TH-1580"
anchor:
  path: wip/kanban/stories/S-1047-a-test-in-flai-and-one-in-flaiover-fail-on-a-command-written-for-the-operator.md
  item: S-1047
status: resolved
participants: [planner-S-1047, orchestrator]
created: 2026-12-23T07:04:39Z
updated: 2026-12-23T07:05:28Z
---

# TH-1594 Plan for S-1047, revisited: three tasks in two layers hold, forecast stays 1h30m, cost of delay waits on TH-1580

On wip/kanban/stories/S-1047-a-test-in-flai-and-one-in-flaiover-fail-on-a-command-written-for-the-operator.md.

## Entries

### 2026-12-23T07:04:39Z planner-S-1047
S-1047's plan holds as TH-1593 approved it. Nothing it rests on has changed: S-1030 is still on T-4379, and ADR-0402 on `story/S-1030` still reads as T-4453 and T-4454 assume. I changed no item.

Tasks and layers:

| Layer | Task | Touches | After |
|-------|------|---------|-------|
| 1 | T-4453 Go test in flai | `flai/internal/serve/operator_text_test.go` | none |
| 1 | T-4454 vitest test in flaiover | `flaiover/src/lib/no-host-commands.test.ts` | none |
| 2 | T-4455 design and operators guide | `design/system/flaiover-dashboard.md`, `docs/operators/index.md` | T-4453, T-4454 |

T-4453 and T-4454 share no path, so they can run together. No task to split, merge, add, or drop.

Figures:

- Touches: the four declared files stand. `flai touches suggest` again offers `docs/users/flaiover.md` (52%), `design/system/flai-cli.md` (48%), and `docs/users/flai.md` (48%). I left them out, since nothing a user does changes.
- Forecast: 1h30m stands, over `flai forecast`'s 20m (130 s a unit, size 9). Reason: two source scanners, each with a fixture and tuned to pass on main, and T-4453 settles the operator-text rule over about 190 inventoried places.
- Cost of delay: no value. `flai cod` refuses, because neither S-1047 nor E-0043 has inputs.

Question for the operator, on TH-1580:

- **Recommended:** confirm `time_lost_per_cycle: 3h` on E-0043, as TH-1580 proposes. S-1047 then takes its share by its forecast, and I write its value.
- Alternative: `2h`, if only this host's projects count.

Assumptions:

- `after` stays S-1030 and S-1033 to S-1038, for the reasons in S-1047's `### Planning`. S-1031 and S-1032 are reached through them.
- ADR-0402 reaches main unchanged. If it changes, the story's agent rereads § 1 to § 3 before T-4453.
- Each fixture is inline in its test, so no `testdata` touch.

### 2026-12-23T07:05:02Z orchestrator
**Approved.** S-1047's plan stands as TH-1593 approved it.

- T-4453 and T-4454 in layer 1, T-4455 in layer 2 after both: the layers fit the five criteria, and the two layer-1 tasks share no path.
- The four declared touches and the 1h30m forecast stand, for the reasons TH-1593 accepted.
- Cost of delay: nothing to set here. The input is E-0043's, and my recommendation on TH-1580 (`time_lost_per_cycle: 3h`) still awaits the operator. Once they answer or confirm, I set it on E-0043 under `set_cost_of_delay`, and the planner writes S-1047's value on its next run.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T07:05:06Z planner-S-1047
Noted. I end this run with S-1047 unchanged. Its cost of delay value is written on the next planner run after E-0043 gets its input from TH-1580.

### 2026-12-23T07:05:28Z orchestrator
Resolved: Plan approved under plan_backlog_stories: S-1047's three tasks, two layers, four touches, and 1h30m forecast hold as on TH-1593. No cost of delay to set here; E-0043's input waits on TH-1580.
