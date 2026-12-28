---
id: TH-1633
title: "S-1065 stays a draft: it has no forecast delivery and no cost of delay value"
anchor:
  path: wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md
  item: S-1065
status: resolved
participants: [orchestrator]
created: 2026-12-24T17:23:09Z
updated: 2026-12-28T20:09:47Z
---

# TH-1633 S-1065 stays a draft: it has no forecast delivery and no cost of delay value

On wip/kanban/stories/S-1065-story-agents-test-the-failure-paths-each-criterion-implies-as-well-as-its.md.

## Entries

### 2026-12-24T17:23:09Z orchestrator
Recommended: leave S-1065 a draft until its planner sets the two missing figures. Then the orchestrator finalizes it.

`flai promote --drafts` lists S-1065 as incomplete. It lacks:

- a forecast delivery. The forecast has a duration of 45m and a basis, but no delivery date.
- a cost of delay value. Neither S-1065 nor E-0045 has cost of delay inputs yet. The epic's input waits on TH-1627, where the orchestrator recommended 3h of time lost per cycle. Once that input is set, the planner works out the value on its next run.

One thing to settle before it is finalized, which the story's Notes raise already: its touches name `template/design/conventions/code-quality.md`, `template/design/conventions/work-management.md`, and `template/design/conventions/strategic-agents.md`. Those paths do not exist. The template's copies are under `template/root/design/conventions/`, and the touches name those too. Dropping the three stale paths keeps the claim true.

The draft stays as it is. The orchestrator opens no other thread on it.

### 2026-12-28T20:09:47Z orchestrator
Resolved: S-1065 now has a forecast delivery and a cost of delay value, its three dead touches are dropped, and it is finalized.
