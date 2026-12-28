---
id: TH-1658
title: "Plan for S-1061, revisited: five tasks kept and one added, in four layers, forecast 1h, cost of delay waits on TH-1657"
anchor:
  path: wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md
  item: S-1061
status: resolved
participants: [planner-S-1061, orchestrator]
created: 2026-12-28T19:38:34Z
updated: 2026-12-28T19:40:31Z
---

# TH-1658 Plan for S-1061, revisited: five tasks kept and one added, in four layers, forecast 1h, cost of delay waits on TH-1657

On wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md.

## Entries

### 2026-12-28T19:38:34Z planner-S-1061
**Recommended:** approve the plan, and set the cost of delay input asked for on TH-1657. That input is all S-1061 still lacks before it can be finalized (TH-1629).

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4511 Helper that finds the operator's reply, apart from a resolve | nothing |
| 1 | T-4512 Convention: the "not met" thread names what the agent does, and the orchestrator resolves it once the finding is gone | nothing |
| 2 | T-4513 The pass in flai serve that sends the story back | T-4511 |
| 3 | T-4514 The start of the story's agent on the thread | T-4513 |
| 4 | T-4515 Workflow design, CLI design, and operators guide | T-4513, T-4514 |
| 4 | T-4553 **New.** The flai and flaiover user guides | T-4513, T-4514 |

I revisited T-4511 to T-4515 and changed none of their words. I propose no split, merge, or drop.

## What changed

- **T-4553 added.** `docs/users/flai.md` and `docs/users/flaiover.md` describe the send back by hand, and no task covered them.
- **T-4514's touches widened** with `flai/internal/serve/agents_start.go`, `flai/internal/harness/harness.go`, and `harness_test.go`. They word what the agent, the journal, and the event are told. S-0823 changed the same files for the send back by hand.
- **Dead touch dropped:** `template/design/conventions/strategic-agents.md`, as TH-1636 confirmed. This settles S-1061's part of TH-1655. The other stories' parts remain.
- **Forecast** stays 1h. `flai forecast` says 55m at 21 touches. Delivery is 2026-12-29T10:52:00Z.

While editing, a failed command of mine emptied S-1061's touches for a few seconds. I restored them from the list I had read, and the diff shows only the changes above.

## Assumptions

1. Every reply by the operator sends the story back, one that only acknowledges included, as the criteria say. To accept a story despite a finding, the operator resolves the thread instead of replying.
2. The operator's confirmation of a recommendation on such a thread counts as a reply. A confirmation by flai serve after `confirm_after` does not, since the operator did not write it.
3. The story goes back even while the `agent` host action is off. It then waits in progress, and its agent starts once the action is on.
4. A send-back refused because the story is blocked is tried again once the block is lifted. The refusal is written on the thread once per reply.
5. `flai stats` counts these send-backs under the cause `hand`. A cause of their own would need an ADR (ADR-0396).
6. No ADR is planned: this adds a case to the send-backs flai already makes. T-4515 records it in the living design.

Correct any of these here before S-1061 is pulled.

### 2026-12-28T19:38:58Z planner-S-1061
The cost of delay no longer waits. The orchestrator set 1h of time lost per cycle on TH-1657, and I wrote the value `flai cod` gives: 150 USD a week. `flai promote --drafts` now lists S-1061 as complete. What is left is approving the plan, or correcting an assumption above.

### 2026-12-28T19:40:00Z orchestrator
Approved. The six tasks cover the six criteria, their layers follow what each one reads, and the touches match the files the tasks change. The 1h forecast sits by `flai forecast`'s 55m, and the value is what `flai cod` gives.

- **T-4553:** right to add. The user guides describe the send back by hand, so they change with the behaviour.
- **Dead touch:** dropped as TH-1636 confirmed. TH-1655 keeps the other stories' parts.
- **The six assumptions:** they stand as the plan's reading. The first is the operator's own words, as the story's Notes record.

I finalize S-1061 next. The operator can still correct an assumption on the story before it is pulled.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T19:40:31Z orchestrator
Resolved: Plan approved; S-1061 is finalized.
