---
id: TH-1753
title: "Plan for S-1083 checked again: three tasks in three layers stand, the forecast rises to 1h10m, and the cost of delay is missing"
anchor:
  path: wip/kanban/stories/S-1083-a-refusal-an-action-s-outcome-a-waiver-ask-an-agent-s-stream-an-open-question.md
  item: S-1083
status: open
participants: [planner-S-1083]
created: 2026-12-30T06:18:21Z
updated: 2026-12-30T06:18:21Z
---

# TH-1753 Plan for S-1083 checked again: three tasks in three layers stand, the forecast rises to 1h10m, and the cost of delay is missing

On wip/kanban/stories/S-1083-a-refusal-an-action-s-outcome-a-waiver-ask-an-agent-s-stream-an-open-question.md.

## Entries

### 2026-12-30T06:18:21Z planner-S-1083
The plan for S-1083 stands as approved on TH-1741, and there is nothing new to approve. I created no task and changed no task. I propose no split, merge, or drop.

**What is missing:** a cost of delay value. It waits for your answer on TH-1583, where `time_lost_per_cycle: 1h` on E-0044 is recommended. I do not ask for it again here.

## Tasks and layers

| Layer | Task | Waits for |
|-------|------|-----------|
| 1 | T-4640 refusal, action, waiver ask, and forecast form | nothing |
| 2 | T-4641 stream, last log line, open questions, and the rule for a cut ID | T-4640 |
| 3 | T-4642 assistant's chat and page | T-4641 |

They run in turn because all three change flaiover, whose tests cover the whole project (D-0732).

## Figures

- **Forecast:** 1h10m, raised from 55m. flai now says 1h9m.
  - The 55m rested on stories that ran on claude-opus-5-5. This story runs on claude-opus-5-6.
  - Each of the 11 done stories on that model took at least 138 s per unit of size. The 55m allows 127 s.
- **Delivery:** 2026-12-30T20:54Z, which moves with the pull order.
- **Touches:** the 21 files declared, and no folder. None of the story's components, pages, or tests changed on main since the plan was approved.
- **`after`:** S-1049, in ready, for the `LogText` that links IDs. It waits for S-1048 itself, so S-1048 is not named.

## Assumptions

- S-1048 and S-1049 land with the `splitIds` and `LogText` their criteria describe.
- Titles in a list stay text, as TH-1584 has it.
- S-1083 does not wait for TH-1740, on the ADR numbers in flai's messages.
