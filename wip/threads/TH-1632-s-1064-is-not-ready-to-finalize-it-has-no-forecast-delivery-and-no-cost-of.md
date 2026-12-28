---
id: TH-1632
title: "S-1064 is not ready to finalize: it has no forecast delivery and no cost of delay value"
anchor:
  path: wip/kanban/stories/S-1064-an-agent-s-tick-of-a-criterion-carries-evidence-and-the-move-to-review-refuses.md
  item: S-1064
status: resolved
participants: [orchestrator]
created: 2026-12-24T17:22:04Z
updated: 2026-12-28T20:05:02Z
---

# TH-1632 S-1064 is not ready to finalize: it has no forecast delivery and no cost of delay value

On wip/kanban/stories/S-1064-an-agent-s-tick-of-a-criterion-carries-evidence-and-the-move-to-review-refuses.md.

## Entries

### 2026-12-24T17:22:04Z orchestrator
Recommended: leave S-1064 a draft until its planner sets the two missing figures, then the orchestrator finalizes it.

`flai promote --drafts` lists S-1064 as incomplete. It lacks:

- a forecast delivery. The forecast has a duration of 1h45m and a basis, but no delivery date.
- a cost of delay value. Neither S-1064 nor E-0045 has cost of delay inputs yet. The epic's input waits on TH-1627, where the orchestrator recommended 3h of time lost per cycle. Once that input is set, the planner works out the value on its next run.

Two things to settle before it is finalized, both of which the story's Notes raise already:

- Its touches include `template/design/conventions/work-management.md` and `template/design/conventions/delegation.md`. Those paths do not exist. The template's copies are under `template/root/design/conventions/`, which the touches also name. Dropping the two stale paths keeps the claim true.
- The planner proposes splitting the story in two, since it names 37 touches across flai, flaiover, the template, and an ADR. If the operator wants the split, it should happen before finalizing, so that each part gets its own forecast and value.

The draft stays as it is. The orchestrator opens no other thread on it.

### 2026-12-28T20:05:02Z orchestrator
Resolved: S-1064 now has a forecast delivery and a cost of delay value, its dead template touches are dropped, and it is split, with the verifier's part on S-1069.
