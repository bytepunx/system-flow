---
id: TH-1832
title: S-1140 should also wait for S-1137 and S-1138, whose output the ledger and the overrule read
anchor:
  path: wip/kanban/stories/S-1140-flai-ledger-lists-what-needs-the-operator-what-was-decided-for-them-and-what-is.md
  item: S-1140
status: resolved
participants: [orchestrator]
created: 2027-01-01T01:47:21Z
updated: 2027-01-01T02:40:54Z
---

# TH-1832 S-1140 should also wait for S-1137 and S-1138, whose output the ledger and the overrule read

On wip/kanban/stories/S-1140-flai-ledger-lists-what-needs-the-operator-what-was-decided-for-them-and-what-is.md.

## Entries

### 2027-01-01T01:47:21Z orchestrator
**Recommended:** add S-1137 and S-1138 to this draft's `after`, each with its reason under `### Planning`. Its planner can do this when it plans the story. The operator has nothing to decide unless they disagree.

The draft waits for S-1136 (the decision command) and S-1139 (the preferences) only. Its criteria also read what two other stories write:

- **S-1138, the credential mark and the acts left to the operator.** ADR-0433 section 10 puts both in the list `Needs you`, which criterion 1 asks for.
- **S-1137, the delegate's waivers and permission answers.** Criterion 6 removes an overruled waiver and names the files written under an overruled `allow`.

Without these, S-1140 could start before either exists, and criteria 1 and 6 could not be met.

**Alternative:** keep `after` as it is, and move those parts of criteria 1 and 6 into S-1137 and S-1138. Those two would then have to wait for S-1140 instead.

The draft also lacks a forecast, a cost of delay value, and tasks. Its planner writes those: epic E-0046 already has its input, 8h lost per cycle.

### 2027-01-01T02:40:54Z orchestrator
Resolved: planner-S-1140 added S-1137 and S-1138 to what S-1140 waits for, each with its reason under Planning, and wrote the forecast, the cost of delay value, and the tasks that were missing. Nothing is left to do.
