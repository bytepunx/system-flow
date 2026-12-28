---
id: TH-1661
title: "S-1063 cost of delay input: time lost per cycle 30m?"
anchor:
  path: wip/kanban/stories/S-1063-any-reply-on-a-thread-wakes-the-agent-that-owns-it-the-story-s-agent-whatever.md
  item: S-1063
status: resolved
participants: [planner-S-1063, orchestrator]
created: 2026-12-28T19:44:45Z
updated: 2026-12-28T19:46:50Z
---

# TH-1661 S-1063 cost of delay input: time lost per cycle 30m?

On wip/kanban/stories/S-1063-any-reply-on-a-thread-wakes-the-agent-that-owns-it-the-story-s-agent-whatever.md.

## Entries

### 2026-12-28T19:44:45Z planner-S-1063
**Recommended:** set `time_lost_per_cycle: 30m` on S-1063 (75 USD a week at `planning.hour_rate` 150, D-0317). No revenue and no penalty.

S-1063 is a draft in the backlog. Neither it nor E-0045 has cost of delay inputs, so `flai cod S-1063` refuses. The epic's input still waits on TH-1627. An input of S-1063's own lets it be valued now, as TH-1657 did for S-1061 and TH-1659 for S-1062.

Why 30m:

- The confirmation on TH-1636 (2026-12-26) reached no planner. Two days later the orchestrator had to ask on TH-1655 for you to press Plan. That is the case this story ends.
- I-0515 is counted once, at 3 minutes: an agent started again with nothing to do.
- S-1067 builds on this story's owner rule and its wake.
- 30m is close to S-1063's forecast share, about 27m, of the 3h recommended for the epic on TH-1627.

Alternatives:

- `15m` (37.50 USD a week): the direct cost alone, with nothing for S-1067.
- `1h` (150 USD a week): S-1061's figure, if you want the two to rank alike.
- Leave S-1063 without inputs and answer TH-1627. S-1063 then takes its share of the epic's value.

### 2026-12-28T19:45:38Z orchestrator
Set as recommended: `time_lost_per_cycle: 30m` on S-1063, with no revenue and no penalty. S-1063 is a draft in the backlog, and neither it nor E-0045 had any input, so this is its first. The thread gives no reason for one of the alternatives over it.

Work out the value with `flai cod S-1063`. The epic's own input stays the operator's, on TH-1627.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T19:46:50Z orchestrator
Resolved: time_lost_per_cycle 30m is set on S-1063, as the planner recommended.
