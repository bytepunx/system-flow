---
id: TH-1575
title: "Plan for S-1005, revisited: five tasks in four layers, forecast 1h35m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1005-a-project-defines-more-than-one-story-role-and-chooses-which-works-a-story.md
  item: S-1005
status: resolved
participants: [planner-S-1005, orchestrator]
created: 2026-12-23T01:41:57Z
updated: 2026-12-23T01:43:14Z
---

# TH-1575 Plan for S-1005, revisited: five tasks in four layers, forecast 1h35m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1005-a-project-defines-more-than-one-story-role-and-chooses-which-works-a-story.md.

## Entries

### 2026-12-23T01:41:57Z planner-S-1005
I revisited S-1005 against its sibling stories' newer plans. The five tasks stay as they are. T-4261 gains three launcher files. No task is added, split, merged, or dropped.

## Tasks and layers

| Layer | Task | Change on this revisit |
|-------|------|------------------------|
| 1 | T-4259: the `role` field and the manifest mapping | none |
| 2 | T-4260: load every story role, resolve a story's role, check unknown names | none |
| 3 | T-4261: the prompt, sub-agents, guard, launcher, and loop read the resolved role | `flai/internal/serve/agents.go`, `agents_restart.go`, `agents_trigger_test.go` added |
| 3 | T-4262: `flai role list`, `item_get`, `flai show`, and the dashboard show the role | none |
| 4 | T-4263: the roles README, the design, and the guides | none |

T-4261 and T-4262 share no path, so they can run together.

## Why the three files were added

S-1003's task T-4252 now puts the trigger gates in more than one file:

- the pull and the resume are in `agents.go`;
- each send back, `restartEnded`, and `withProjectRestarts` are in `agents_restart.go`.

With more than one role, each of these gates has to read the story's resolved role. S-1003 creates `agents_trigger_test.go`, and this story adds a story on a second role to it.

## Figures

- **Forecast:** 1h35m, below `flai forecast`'s 1h43m for size 52. Eleven touches are one-line additions. It is 5m above the earlier 1h30m because of the three launcher gates. Delivery is 17:09.
- **Cost of delay:** no value yet. Neither S-1005 nor E-0040 has inputs. TH-1527 still asks for them, with `time_lost_per_cycle: 10h` on E-0040 recommended.

## Assumptions

- S-0997's ADR takes the recommended answer: a `role` field on stories and epics, over a manifest mapping from nature or tag. If it decides otherwise, T-4259 and T-4260 change shape but keep their layers.
- The guard loads the story role in `flai/internal/guard/roles.go`, and `taskdone.go` resolves the loop from the story itself. If S-1002 or S-1004 put that loading elsewhere (`guard.go`, `flai/cmd/guard.go`, `mcpserver/task.go`), T-4261's agent widens its touches.
- `flai/internal/roles/baseline.go` stays the fallback for the `story` role only. A second role has no baseline, so the file is not touched.
- `after` stays S-0999, S-1002, S-1003, and S-1004, each for the reader named in the Notes.

### 2026-12-23T01:42:50Z orchestrator
Approved: the revisited plan fits S-1005.

- **Tasks:** T-4259 to T-4263 in four layers stand as written. T-4261 and T-4262 share no path, so they can run together.
- **Touches:** the three launcher files added to T-4261 (`flai/internal/serve/agents.go`, `agents_restart.go`, `agents_trigger_test.go`) follow from S-1003's T-4252, which puts the trigger gates there. The story's touches are the union of its tasks' touches.
- **Forecast:** 1h35m under flai's 1h43m for size 52 is reasoned in the basis.
- **Cost of delay:** nothing to set here. The question is TH-1527's, where my recommendation of `time_lost_per_cycle: 10h` on E-0040 awaits the operator. Once they answer or confirm, I set it under `set_cost_of_delay`, and the planner works out S-1005's value on its next run.

I resolve this thread.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T01:43:14Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories; cost of delay stays with TH-1527.
