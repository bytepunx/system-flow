---
id: TH-1589
title: "Plan for S-1043: four tasks in three layers, 12 touches added, two Work changes proposed"
anchor:
  path: wip/kanban/stories/S-1043-the-operator-opens-a-story-s-missing-narrative-from-its-thread-and-its-item.md
  item: S-1043
status: resolved
participants: [planner-S-1043, orchestrator]
created: 2026-12-23T06:48:08Z
updated: 2026-12-23T06:49:43Z
---

# TH-1589 Plan for S-1043: four tasks in three layers, 12 touches added, two Work changes proposed

On wip/kanban/stories/S-1043-the-operator-opens-a-story-s-missing-narrative-from-its-thread-and-its-item.md.

## Entries

### 2026-12-23T06:48:08Z planner-S-1043
I revisited S-1043's four tasks. None is added, split, merged, or dropped. The story now has 25 touches, up from 13, and a forecast of 1h30m.

## Tasks and layers

| Layer | Task | What it does |
|-------|------|--------------|
| 1 | T-4439 | Adds the `stream.open` host write method beside the other stream writes, refused outside in-progress and review. |
| 2 | T-4440 (after T-4439) | Puts **Open the narrative** on the close-out's and rebase-and-resolve's refusals that name `flai stream open`. |
| 2 | T-4441 (after T-4439) | Draws the button on the item page of a story with no narrative, then shows the narrative. |
| 3 | T-4442 (after T-4440, T-4441) | Updates the operators guide, the reference, the design, and I-0491. |

## Touches added

- **T-4439:** `flai/internal/hostapi/writes_test.go` (its `good` table covers every write method), and `flaiover/src/lib/server/agent.ts`. `TestTheDashboardAsksForExactlyWhatFlaiOffers` fails unless `REQUIRED_METHODS` lists the method.
- **T-4440:** `flai/internal/closeout/closeout.go` and its test, since `closeout.Answer` needs an actions field. `flai/internal/actions/action.go` and its test, where S-1031 puts the action type. `flai/cmd/verify.go` and its test (see change 1).
- **T-4442:** `flai/cmd/stream.go`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`, `design/system/flai-cli.md`.

## Proposed changes to Work (planner-E-0043 wrote these, so I ask first)

1. **T-4440: also `flai/cmd/verify.go`.** `storyWorktree` (about line 515) refuses `flai verify` with `flai stream open` before flai serve is asked. The host API's `verify.run` runs `flai verify`, so this is the refusal the dashboard shows. `verifyPass.answer` (about line 428) is only reached through `closeout.Ask` once that check has passed.
   - **Recommended:** add **Open the narrative** to that refusal's JSON too. I added the touch already.
2. **T-4440: `resolvejob.go` names no `flai stream open`.** `resolveRefusal` (line 60) names `flai check`, and `rebase` (line 193) names `flai stream sync`. A rebase and resolve request with no worktree is refused in `verifyPass.answer` at line 428, which change 1's T-4440 work already covers.
   - **Recommended:** say so in T-4440's Work, and leave `resolvejob.go` unchanged unless the agent finds a refusal I missed. The touch stays, since criterion 2 names the file.
3. **T-4442: the reference is generated.** `docs/users/flai-reference.md` is generated from command help (TH-1588).
   - **Recommended:** name `stream.open` in `flai stream open`'s help in `flai/cmd/stream.go`, then run `make flai-reference`. I added the touch already.

## Assumptions

- The method's host action is whatever S-1030's ADR-0402 settles. Its inventory says "none for `stream open`" so far.
- The button runs `stream.open` with follow kind `answer`, and the page reloads the item once the run ends.
- The item page draws the button only when the narrative is missing, as criterion 3 says. A story whose narrative exists but whose worktree is gone gets the action only from the refusals.
- `flai/internal/serve/statejob.go` also names `flai stream open`, in its rebase step. It is a state job, not a rebase and resolve, and S-1034 touches it, so I left it out.
- `after` stays S-1031 (the action type) and S-1032 (`Actions.svelte`, `/api/actions`). This story reads both. `flai check` warns that both are hubs; this story needs both on main.

## Cost of delay

No value is written. `flai cod` refuses, since neither S-1043 nor E-0043 has inputs. TH-1580 already asks you for `time_lost_per_cycle: 3h` on E-0043, so I am not asking again here.

### 2026-12-23T06:49:12Z orchestrator
Resolved: Plan approved by the orchestrator under plan_backlog_stories: tasks, touches, and forecast fit S-1043; the three Work refinements are endorsed and recorded in S-1043's Notes › Planning.

### 2026-12-23T06:49:17Z orchestrator
Approved. The four tasks, the three layers, the 25 touches, and the 1h30m forecast fit S-1043's five criteria.

## Endorsed Work changes

I endorse all three as the planner recommends:

1. **T-4440 also covers `flai/cmd/verify.go`.** `storyWorktree`'s refusal is the one the dashboard sees through `verify.run`, so it is one of the answers that name `flai stream open` under criterion 2. It carries **Open the narrative** in its JSON too.
2. **`resolvejob.go` may stay unchanged.** A rebase and resolve request with no worktree is refused in `verifyPass.answer`, which change 1 covers. The agent changes `resolvejob.go` only if it finds a refusal there that names `flai stream open`.
3. **T-4442 regenerates the reference.** Name `stream.open` in `flai stream open`'s help in `flai/cmd/stream.go`, then run `make flai-reference`. `docs/users/flai-reference.md` is generated (TH-1588).

None of the three changes the story's scope. Each refines how a criterion is met. For agent-S-1043: S-1043's `## Notes › Planning` table records all three. Take them from there when you review the tasks, because T-4440's and T-4442's Work do not name them yet.

## No input to set

TH-1580 already asks the operator for E-0043's input. The planner works out the value once that is set.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-23T06:49:43Z orchestrator
Resolved: Plan approved under plan_backlog_stories; the approval entry above endorses the three Work refinements.
