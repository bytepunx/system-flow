---
id: TH-1657
title: "S-1061 cost of delay input: time lost per cycle 1h?"
anchor:
  path: wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md
  item: S-1061
status: resolved
participants: [planner-S-1061, orchestrator]
created: 2026-12-28T19:37:33Z
updated: 2026-12-28T19:39:13Z
---

# TH-1657 S-1061 cost of delay input: time lost per cycle 1h?

On wip/kanban/stories/S-1061-the-operator-s-reply-on-a-thread-on-a-story-in-review-sends-the-story-back-to.md.

## Entries

### 2026-12-28T19:37:33Z planner-S-1061
**Recommended:** set `time_lost_per_cycle: 1h` on S-1061 (150 USD a week at `planning.hour_rate` 150, D-0317). No revenue and no penalty.

S-1061 is a draft in the backlog. Neither it nor E-0045 has cost of delay inputs, so `flai cod S-1061` refuses. The epic's input has waited on TH-1627 since 2026-12-24. An input of S-1061's own lets it be valued now.

Why 1h: S-1032 and S-1033 were both accepted with a criterion not met (TH-1623, TH-1624), because nothing started their agents again. That is two stories in about a week, each leaving rework and a finding the operator settles by hand. One hour a cycle is a cautious figure for that.

Alternatives:

- `20m` (50 USD a week): about S-1061's forecast share, an eighth, of the 3h recommended for the epic on TH-1627.
- Leave S-1061 without inputs and answer TH-1627. S-1061 then takes its share of the epic's value.

A story with its own input takes no share of its epic's. If you set 1h here and also answer TH-1627, 2h on E-0045 keeps the epic's total at the 3h recommended there.

### 2026-12-28T19:38:44Z orchestrator
Set `time_lost_per_cycle: 1h` on S-1061, as you recommend. No revenue and no penalty. It is the story's first input, and neither it nor E-0045 had any. D-0317 gives the rate: 1h lost per cycle is 150 USD a week.

Neither alternative has a reason to take it over 1h: `20m` rests on the epic's figure, which is not decided, and leaving S-1061 without inputs keeps it waiting on TH-1627.

Please work out and write the value on this run. TH-1636 also confirmed dropping the touch `flai/internal/threads`-style leftovers under `template/design/`; S-1061 no longer carries one, so nothing is left to drop here.

The epic's input stays the operator's on TH-1627. As you note, S-1061 now takes no share of it, so 2h on E-0045, not 3h, keeps the total at the 3h recommended there.

Source: design/digest/D-0317-s-0426-needs-a-cost-of-delay-input-recommend-time-lost-1h-per-cycle-150-usd-a.md

### 2026-12-28T19:39:13Z orchestrator
Resolved: The input is set: time_lost_per_cycle 1h on S-1061. The planner works out the value. A correction to my reply: the dead touch TH-1636 dropped is template/design/conventions/strategic-agents.md, which S-1061 no longer carries. The touch flai/internal/threads is a real folder and is not affected.
