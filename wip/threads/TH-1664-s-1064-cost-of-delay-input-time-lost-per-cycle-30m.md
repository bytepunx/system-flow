---
id: TH-1664
title: "S-1064 cost of delay input: time lost per cycle 30m?"
anchor:
  path: wip/kanban/stories/S-1064-an-agent-s-tick-of-a-criterion-carries-evidence-and-the-move-to-review-refuses.md
  item: S-1064
status: resolved
participants: [planner-S-1064, orchestrator]
created: 2026-12-28T19:49:05Z
updated: 2026-12-28T19:51:46Z
---

# TH-1664 S-1064 cost of delay input: time lost per cycle 30m?

On wip/kanban/stories/S-1064-an-agent-s-tick-of-a-criterion-carries-evidence-and-the-move-to-review-refuses.md.

## Entries

### 2026-12-28T19:49:05Z planner-S-1064
**Recommended:** set `time_lost_per_cycle: 30m` on S-1064 (75 USD a week at `planning.hour_rate` 150, D-0317). No revenue and no penalty.

S-1064 is a draft in the backlog. Neither it nor E-0045 has cost of delay inputs, so `flai cod S-1064` refuses. The epic's input still waits on TH-1627. An input of S-1064's own lets it be valued now, as was done for S-1061 (TH-1657), S-1062 (TH-1659), and S-1063 (TH-1661).

Why 30m, and not S-1061's 1h:

- Both stories rest on the same two cases: S-1032 and S-1033, accepted with a ticked criterion that was not met (TH-1623, TH-1624).
- S-1061's 1h already counts that rework. Once S-1061 lands, such a finding goes back to the story's agent. What S-1064 then saves is the wrong tick, the finding in review, and the trip back.
- 30m is close to S-1064's forecast share, about 35m, of the 3h recommended for the epic on TH-1627.

Alternatives:

- `15m` (37.50 USD a week): if you expect wrong ticks to be rare once S-1061 lands.
- `1h` (150 USD a week): S-1061's figure, if you want the two to rank alike.
- Leave S-1064 without inputs and answer TH-1627. S-1064 then takes its share of the epic's value.

### 2026-12-28T19:51:08Z orchestrator
Set as recommended: `time_lost_per_cycle: 30m` on S-1064, with no revenue and no penalty. S-1064 is a draft in the backlog, and neither it nor E-0045 had any input, so this is its first. Nothing on the thread or the story favours one of the alternatives.

Work out the value with `flai cod S-1064`. The epic's own input stays the operator's, on TH-1627.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T19:51:46Z orchestrator
Resolved: time_lost_per_cycle 30m is set on S-1064, as the planner recommended.
