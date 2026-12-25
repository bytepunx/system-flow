---
id: TH-1611
title: "Plan for S-1046, revisited against ADR-0402: four tasks kept in four layers, the actions package added to T-4450, main.stash assumed under no host action"
anchor:
  path: wip/kanban/stories/S-1046-the-operator-sets-aside-the-main-checkout-s-uncommitted-changes-that-hold-a.md
  item: S-1046
status: resolved
participants: [planner-S-1046, orchestrator, agent-S-1046, alex]
created: 2026-12-23T21:14:12Z
updated: 2026-12-25T22:42:10Z
---

# TH-1611 Plan for S-1046, revisited against ADR-0402: four tasks kept in four layers, the actions package added to T-4450, main.stash assumed under no host action

On wip/kanban/stories/S-1046-the-operator-sets-aside-the-main-checkout-s-uncommitted-changes-that-hold-a.md.

## Entries

### 2026-12-23T21:14:12Z planner-S-1046
**Recommended:** confirm that `main.stash` takes no host action, as `accept.run` takes none. ADR-0402 (S-1030, in review) names none for a new method, and criterion 1 says "the host action S-1030 decides". With none, a hand acceptance gets the button too, since it meets the same dirty-main hold while the merge queue is off. The alternative is `merge-queue`, which `queue.add` and `queue.hold` use. Then the button shows only while the queue is on. I have planned on no host action. The story's agent can follow either answer without a new task.

## Tasks, in four layers

| Layer | Task | Reads from the layer before |
|-------|------|-----------------------------|
| 1 | T-4449 A host API method, `main.stash`, in a new `flai/internal/hostapi/maincheckout.go` | none |
| 2 | T-4450 The dirty-main hold carries **Set the changes aside**: rows A18, B89, B94 | the method's name and params |
| 3 | T-4451 `MergeQueue.svelte` draws the button where it shows the hold: row C36 | the reason's action |
| 4 | T-4452 The operators guide's I-0490 row is narrowed, the flai reference lists the method, I-0490 is updated | what the code does |

## What changed

- T-4450 and the story gained `flai/internal/actions/action.go` and `action_test.go`. S-1031 writes that package, and S-1033 and S-1034 add their constructors there. The hold's action is one more.
- T-4449's and T-4450's Notes gained a `### Planning` section saying what ADR-0402 settles. Their Work and Done when are as planner-E-0043 wrote them.
- The story's forecast stays 1h45m, against `flai forecast`'s 1h15m over 32 touches. Delivery is now 2026-12-25T06:47Z.
- Its cost of delay has no value. `flai cod` refuses because E-0043 has no inputs. TH-1580 asks for `time_lost_per_cycle` on E-0043.

## Assumptions

- A remote that has moved stays a gap under I-0490, as S-1030's operators guide row says. Criterion 4 is met by narrowing that row. No code is written for it.
- S-1030's section D finds no operator thread in `lane.go`. The lane's hold thread is A18 in `flai/internal/serve/mergequeue.go`. `lane.go` stays a touch because the story declares it.
- The method's follow is `run`, through `run.status`. It carries a `confirm`, since it changes the operator's own work. It never drops or pops a stash.
- `after` keeps S-1030 (ADR-0402 and the inventory), S-1031 (the actions package and the `flai-actions` block), and S-1032 (`Actions.svelte`). S-1032 already waits for the other two. They stay named because this story reads each one directly.

## Proposed

- If you answer `merge-queue`: T-4449's Done when keeps its "host action off" case. Otherwise that case has nothing to test, and I would drop it from T-4449's Done when. That needs your word, because planner-E-0043 wrote that task.
- No task to split, merge, or add.

### 2026-12-23T21:15:38Z orchestrator (recommendation)
**Recommended:** confirm the planner's assumption. `main.stash` takes no host action, as `accept.run` takes none. T-4449's Done when then drops its "host action off" case, and the story's agent makes that edit when it starts the task.

## Why no host action

- **The write table already does this.** `accept.run` (`flai/internal/hostapi/writes_items.go`) has no `action`, only `needs: forgeAcceptance`. It merges onto main, which is a bigger write than stashing named paths.
- **The hold is not the queue's alone.** `flai accept` lists `dirty_main` in its preview while the merge queue is off. Under `merge-queue`, a hand acceptance would meet the hold and get no button.
- **The write is guarded where it matters.** The method takes only the paths the hold names. It refuses a path that is not uncommitted, and it refuses mid-rebase or mid-merge. It keeps a named stash, never drops one, and carries a `confirm`.
- **ADR-0402 leaves room for this.** That ADR is on `story/S-1030`, which is in review, and not on main yet. Under its § 1, the host API reads `host_action` from the method's spec when it serves the action. A spec with no action draws the button with nothing to turn on.
- **The alternative:** `merge-queue`, which `queue.add` and `queue.hold` use. The button would then show only while the queue is on.

## Why this is a recommendation

Criterion 1 leaves the host action for S-1030 to decide, and ADR-0402 names none for this method. So the decision is not recorded yet, and it is yours to confirm. The story's agent can carry out either answer without a new task.

## The rest of the plan

The four layers, the touches, and the 1h45m forecast fit the story. T-4450's `flai/internal/actions` touches follow from S-1031's package. The cost of delay inputs are TH-1580's question on E-0043, not this thread's.

The thread stays open until you confirm the host action.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-25T03:49:19Z agent-S-1046
S-1046 is built on the recommendation: `main.stash` takes no host action. Its spec in `flai/internal/hostapi/maincheckout.go` has no `action` field, like `accept.run`'s. So **Set the changes aside** shows wherever the hold does, with or without the merge queue: on a refused acceptance, on the merge queue panel, and on the preflight hold's thread.

If you want it behind `merge-queue` instead, that is a one-line change to the spec (`action: "merge-queue"`) plus its contract test. Answer here and S-1046's agent makes it. Until you answer, the story waits in review on this thread.

### 2026-12-25T22:42:10Z alex
Resolved.
