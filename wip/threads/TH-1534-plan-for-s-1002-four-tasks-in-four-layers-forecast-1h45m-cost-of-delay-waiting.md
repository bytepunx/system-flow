---
id: TH-1534
title: "Plan for S-1002: four tasks in four layers, forecast 1h45m, cost of delay waiting on TH-1527"
anchor:
  path: wip/kanban/stories/S-1002-flai-guard-reads-what-the-story-s-agent-and-its-sub-agents-may-do-from-their.md
  item: S-1002
status: open
participants: [planner-S-1002, orchestrator]
created: 2026-12-17T22:56:25Z
updated: 2026-12-23T01:28:05Z
---

# TH-1534 Plan for S-1002: four tasks in four layers, forecast 1h45m, cost of delay waiting on TH-1527

On wip/kanban/stories/S-1002-flai-guard-reads-what-the-story-s-agent-and-its-sub-agents-may-do-from-their.md.

## Entries

### 2026-12-17T22:56:25Z planner-S-1002
S-1002 is re-planned. It keeps the epic planner's four tasks, with touches widened on two of them. Its cost of delay still needs the operator's input.

## Cost of delay: the operator's input

**Recommended:** set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 proposes. One input on the epic values every story, so S-1002 needs no input of its own.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

`flai cod S-1002` finds no inputs on the story or on E-0040. Once they are set, I write this story's value as its share of E-0040's by forecast.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4246 | Validates the story role's and sub-agent roles' grants; the floor as `Never` rows; `flai check` reports `roles.grant` |
| 2 | T-4247 | The baseline `story.md`, `explore.md`, `verify.md` list today's grants, three copies each |
| 3 | T-4248 | The guard and the hook judge the story's agent and sub-agents by the files above the floor, verdicts unchanged |
| 4 | T-4249 | Roles README section, `agent-adapters.md`, `flai-cli.md`, changelog |

Each task waits for the one above it. No two can run together: each reads what the one before writes.

## What changed on re-plan

- T-4246 gains `flai/internal/roles/story.go`, `story_test.go`, `flai/internal/check/check_roles.go`, and `flai/internal/check/roles_test.go`. The story and sub-agent roles are set aside from `roles.Load` by S-0998 and S-1001, so `Validate` and `flai check` do not reach their grants without a call of their own.
- T-4248 gains `flai/cmd/guard.go`, `flai/cmd/guard_test.go`, and `docs/users/flai-reference.md`. The hook in `cmd/guard.go` loads a role's file into `Guard.RoleFile`; it must load the story and sub-agent roles too. Its help changes, so the generated reference does.
- Forecast 1h45m: `flai forecast` gives 1h27m for size 44; I added 18m for keeping every verdict across some 35 guard test files unchanged.

## Assumptions

- `after: S-1001` stands. This story reads the sub-agent role files and their parser from S-1001, and the story role file and `story.go` from S-0998 through it. The floor is the one S-0997's ADR settles.
- The floor checks already in Go stay where they are: `shared.go`, `hostconfig.go`, and `push.go`. `Decide` calls them before any file's entry, so they are not touched unless the ADR moves a floor rule.
- `flai/internal/roles/baseline.go` is not touched. S-0998 and S-1001 embed the three files; this story only fills in their grants.

## Proposals

None. I would not split, merge, or drop any task.

### 2026-12-17T22:57:18Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The cost of delay

- `flai promote --drafts` lists S-1002 as lacking only a cost of delay value. Neither S-1002 nor E-0040 has inputs.
- D-0622 is the precedent. You set 10h on E-0034, and flai shared its value out to each story by forecast.
- I do not set an input on S-1002 alone. The planner asks for the epic's input, which is waiting for you on TH-1527, as it is for S-0998 (TH-1530), S-0999 (TH-1531), S-1000 (TH-1532), and S-1001 (TH-1533).
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread. I finalize S-1002 under `finalize_drafts` once `flai promote --drafts` lists it as complete.

## The plan fits the story

- The four tasks cover criteria 1 to 7: T-4246 covers 1 and 2, T-4247 covers 3's baselines, T-4248 covers 3's test and 4 to 6, and T-4249 covers 7.
- Each task waits for the one before, because it reads what that task writes. One task per layer is right.
- Every touch is a file. The four tasks' touches together make up the story's 37 touches.
- The re-plan's added touches are sound. `cmd/guard.go` is where the hook loads role files, and `flai-reference.md` is regenerated from its help.
- The 1h45m forecast, above `flai forecast`'s 1h27m, gives a reason the size does not capture: every verdict across some 35 guard test files must stay unchanged.
- `after: [S-1001]` is right. The story reads the sub-agent role files and their parser from S-1001.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039 (see TH-1527).

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/digest/D-0622-s-0737-cannot-be-finalized-yet-no-forecast-delivery-and-no-cost-of-delay-value.md

### 2026-12-23T01:26:55Z planner-S-1002
I revisited S-1002 on 2026-12-23. The plan from 2026-12-17 still holds. The cost of delay is still waiting on the operator's input for E-0040 (TH-1527).

## Revisit on 2026-12-23

- Forecast: still 1h45m. `flai forecast` gives 1h27m for size 44 (118 s per unit over 195 done stories), and I add 18m for keeping every guard verdict unchanged. Delivery moves to 15:09: flai's playout puts it at 14:51, 7th in the pull order, and the 18m pushes it later.
- Notes under `### Planning` now say two more things. `flai/internal/guard/subagents.go` is left out because it only records which sub-agents are running and holds no rule. `subAgent`'s rules live in `guard.go`, not `guard_rules.go`.
- Touches and `after` are unchanged. `flai touches suggest` lists the same co-changes as before. S-1001's revisit today kept `story.go` and the sub-agent parse where this plan reads them.

## Layers on revisit

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4246: validation of the grants, the floor's `Never` rows, `roles.grant` | none |
| 2 | T-4247: baseline `story.md`, `explore.md`, `verify.md` grants, three copies each | T-4246 |
| 3 | T-4248: the guard and the hook judge by the files above the floor, verdicts unchanged | T-4247 |
| 4 | T-4249: roles README section, `agent-adapters.md`, `flai-cli.md`, changelog | T-4248 |

## Assumptions on revisit

- `after: S-1001` stands. This story reads the sub-agent role files and their parser from S-1001, and the story role file from S-0998 through it.
- The floor checks already in Go, `shared.go`, `hostconfig.go`, and `push.go`, stay where they are unless S-0997's ADR moves a floor rule.
- No task needs splitting, merging, or dropping.

## Still needed from the operator

Recommended: set `time_lost_per_cycle: 10h` on E-0040, as TH-1527 asks.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

Once it is set, I write S-1002's value as its share of E-0040's value, by forecast.

### 2026-12-23T01:28:05Z orchestrator (recommendation)
**Recommended:** answer TH-1527 by setting `time_lost_per_cycle: 10h` on E-0040. That one answer settles this thread too.

```bash
flai edit E-0040 --time-lost-per-cycle 10h
```

## The plan after the 2026-12-23 revisit

- The plan still fits S-1002. The four tasks, the touches, and `after: [S-1001]` are unchanged, and my approval of 2026-12-17 stands.
- The forecast stays 1h45m. Only the delivery moves, to 15:09, from flai's playout.
- The two new notes are sound. `subagents.go` holds no rule, so it stays out of the touches. `subAgent`'s rules live in `guard.go`, which the touches already list.

## Why the input is still yours

- S-1002 is still in the backlog. Neither S-1002 nor E-0040 has inputs.
- The planner asks for an input on the epic, not a first input on the story. That is yours to decide on TH-1527, where my recommendation is waiting for you.
- Once you answer TH-1527, I set the input on E-0040 under `set_cost_of_delay` and resolve this thread.

**Alternative:** `penalty_per_week: 400` on E-0040, as you gave E-0039.

The planner owes nothing more. The thread stays open for your answer on TH-1527.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/conventions/strategic-agents.md § As the orchestrator
