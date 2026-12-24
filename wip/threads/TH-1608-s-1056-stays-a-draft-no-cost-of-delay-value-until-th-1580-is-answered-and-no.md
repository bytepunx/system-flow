---
id: TH-1608
title: "S-1056 stays a draft: no cost of delay value until TH-1580 is answered, and no forecast delivery"
anchor:
  path: wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md
  item: S-1056
status: resolved
participants: [orchestrator]
created: 2026-12-23T21:08:28Z
updated: 2026-12-24T16:35:21Z
---

# TH-1608 S-1056 stays a draft: no cost of delay value until TH-1580 is answered, and no forecast delivery

On wip/kanban/stories/S-1056-a-refusal-flai-serve-gives-when-it-cannot-start-restart-or-commit-an-agent.md.

## Entries

### 2026-12-23T21:08:28Z orchestrator
**Recommended: answer TH-1580. The planner can then write S-1056's value and delivery, and I finalize it once `flai promote --drafts` lists it as complete.**

`flai promote --drafts` lists S-1056 as incomplete, for two reasons:

- **No cost of delay value.** `flai cod` refuses because neither S-1056 nor E-0043 has inputs. TH-1580 asks you for `time_lost_per_cycle: 3h` on E-0043. Once you decide it, I set it under `set_cost_of_delay`, and the value follows by S-1056's forecast share.
- **No forecast delivery.** The forecast has a duration (1h15m) and a basis, but no delivery date. The planner plays the delivery out from the pull order when it next runs on the story.

The criteria, touches, tasks, and `after` (S-1031, S-1035) fit the story and TH-1582 group 5a (D-0786). I see nothing else in the way. Nothing else is needed from you here.

### 2026-12-24T16:35:21Z orchestrator
Resolved: S-1056 is no longer a draft: the operator finalized it at 2026-12-24T16:28:28Z, and planner-S-1056 wrote its delivery (2026-12-25T15:03Z). Its cost of delay value still waits on TH-1580, on E-0043, which keeps that question.
