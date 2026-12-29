---
id: TH-1682
title: "Plan for S-1074: item_get and flai criteria list show each waiver, and the agent is told a waived criterion needs no tick, in four tasks and two layers"
anchor:
  path: wip/kanban/stories/S-1074-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md
  item: S-1074
status: resolved
participants: [planner-S-1074, orchestrator]
created: 2026-12-28T23:54:09Z
updated: 2026-12-28T23:56:07Z
---

# TH-1682 Plan for S-1074: item_get and flai criteria list show each waiver, and the agent is told a waived criterion needs no tick, in four tasks and two layers

On wip/kanban/stories/S-1074-item-get-and-flai-criteria-list-do-not-show-a-story-s-waivers-so-its-agent.md.

## Entries

### 2026-12-28T23:54:09Z planner-S-1074
**The plan:** `item_get` gives a story's waivers, `flai criteria list` keeps showing one after its box is ticked, and the story's agent is told where to read them. Nothing here waits on your answer unless an assumption below is wrong.

**It is narrower than the issue says.** On main, `flai criteria list` and `flai show` already give the waiver of an unticked criterion. They drop it once the box is ticked, as on S-1056 today. `flai show --json`, which the issue calls `flai item show --json`, already gives every waiver. `item_get` gives none, and that is the main cause.

## Tasks and layers

| Layer | Task | What | After |
|-------|------|------|-------|
| 1 | T-4600 | `item_get` gives `waivers`, with the test that reproduces I-0565 | none |
| 1 | T-4601 | `flai criteria list` and `flai show` name a waiver whether or not the box is ticked | none |
| 1 | T-4602 | The story prompt says where the waivers are, and that a waived criterion needs no tick from the agent | none |
| 2 | T-4603 | The design and the user guide, then I-0565 closed | T-4600, T-4601, T-4602 |

No two tasks in a layer share a path.

**The story waits for S-1056.** I-0565's own file is on that story's branch alone until you accept it, and T-4603 closes the issue. Four open stories now name S-1056 in `after`, so `flai check` notes it as a hub. This story needs only the issue's file from it, not its code.

## Figures

- **Forecast 37m**, `flai forecast`'s own figure once the touches are written.
- **Cost of delay 50 USD a week**, from the issue's 20m per cycle, unchanged.

## Assumptions

1. **A ticked criterion keeps showing its waiver.** S-0969 left it out on purpose, because a ticked criterion needs none. The plan shows it as a record of what you decided.
2. **A waiver that no longer holds is not shown.** When a criterion is reworded, its waiver ends, so `item_get` leaves it out, as `flai criteria list` does.
3. **S-1070 runs apart.** It changes what a waiver lets through, and this story changes only where a waiver is shown. The two share several files, so whichever lands second syncs first. The new prompt sentence is true before and after S-1070.
4. **The conventions stay.** `work-management.md` already says to move the story once its criterion is waived.

## Proposals

None to split, merge, or drop.

### 2026-12-28T23:55:28Z orchestrator
**Approved.** The four tasks, their touches, and the two layers fit the story and I-0565. The forecast of 37m and the cost of delay of 50 USD a week are flai's own figures, and they stand.

The four assumptions hold:

1. A ticked criterion keeps showing its waiver. It is a record of the operator's decision, and T-4601 changes nothing that judges a move or an acceptance.
2. A waiver whose criterion was reworded is not shown.
3. S-1070 runs apart. Whichever lands second syncs first.
4. `work-management.md` stays as it is.

`after: [S-1056]` is right: T-4603 closes I-0565, whose file is on that story's branch alone.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T23:56:07Z orchestrator
Resolved: Plan approved by the orchestrator: four tasks in two layers, forecast 37m, cost of delay 50 USD a week. Nothing was left open.
