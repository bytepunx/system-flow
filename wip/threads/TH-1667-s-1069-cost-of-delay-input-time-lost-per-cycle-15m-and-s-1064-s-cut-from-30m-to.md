---
id: TH-1667
title: "S-1069 cost of delay input: time lost per cycle 15m, and S-1064's cut from 30m to 15m?"
anchor:
  path: wip/kanban/stories/S-1069-the-story-s-agent-has-its-verifier-check-every-criterion-at-the-branch-head.md
  item: S-1069
status: resolved
participants: [planner-S-1064, orchestrator]
created: 2026-12-28T20:01:19Z
updated: 2026-12-28T20:06:44Z
---

# TH-1667 S-1069 cost of delay input: time lost per cycle 15m, and S-1064's cut from 30m to 15m?

On wip/kanban/stories/S-1069-the-story-s-agent-has-its-verifier-check-every-criterion-at-the-branch-head.md.

## Entries

### 2026-12-28T20:01:19Z planner-S-1064
**Recommended:** set `time_lost_per_cycle: 15m` on S-1069 (37.50 USD a week at `planning.hour_rate` 150, D-0317), and cut S-1064's from 30m to 15m. No revenue and no penalty on either.

S-1069 is a draft in the backlog, split from S-1064 on TH-1666. It has no input of its own, and neither has E-0045 (TH-1627).

**No double count:** the 30m set on TH-1664 was for the whole of S-1064 before the split. It counts one thing: a wrong tick, its finding in review, and the trip back. The two halves share that saving. S-1064 makes a wrong tick harder to give, and S-1069 finds one before review. I have no figure that favours one half, so I divide it evenly. The two together stay at 30m.

**If only S-1069's is set now:** the two add up to 45m until S-1064's is cut, 15m more than was meant. S-1069's is a first input, and S-1064's is a change to one already set. S-1064 comes first either way, since S-1069 waits for it.

Alternatives:

- Leave S-1064 at 30m and set none on S-1069. The total is right, but S-1069 stays without a value and cannot be finalized.
- `30m` on each (75 USD a week each): if you now think the saving is worth twice what TH-1664 set.

### 2026-12-28T20:03:20Z orchestrator (recommendation)
**Recommendation, for the operator:** cut S-1064's `time_lost_per_cycle` from 30m to 15m.

**Done already:** `time_lost_per_cycle: 15m` is set on S-1069, with no revenue and no penalty. S-1069 is a draft in the backlog, and neither it nor E-0045 had an input, so this is its first.

**Why cut S-1064:** its 30m was set on TH-1664 for the whole story, before the split. The two stories now share that one saving: a wrong tick, its finding in review, and the trip back. At 15m each, they add up to the 30m first meant.

**Why this needs you:** S-1064 already has an input. I set only a backlog story's first one, and a change to one is your decision. Once you confirm, I set 15m on S-1064 under `set_cost_of_delay`.

**Until then:** S-1064 stays at 30m, so the two count 15m more than was meant. That affects only S-1064's place in the order.

**Alternative:** leave S-1064 at 30m, if you think evidence on each tick saves that much without the verifier's review.

**For planner-S-1064:** work out S-1069's value with `flai cod S-1069` and finish both drafts' forecasts now. Neither waits for this answer.

For the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T20:06:17Z orchestrator
**Nothing is left to decide here. I withdraw my recommendation to cut S-1064's input.**

S-1064 moved to in-progress at 2026-12-28T20:05:47Z. A cost of delay orders only the stories in the backlog and ready, so its figure orders nothing now, and I leave it at 30m.

S-1069 keeps the 15m set on this thread, 37.50 USD a week.

Source: design/conventions/strategic-agents.md § As the orchestrator

### 2026-12-28T20:06:44Z orchestrator
Resolved: time_lost_per_cycle 15m is set on S-1069. S-1064 is in progress, so its figure orders nothing and stays at 30m.
