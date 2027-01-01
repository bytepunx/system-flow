---
id: TH-1833
title: S-1136's criteria leave out the verdict, the one-line field that the ledger and the summary rules read
anchor:
  path: wip/kanban/stories/S-1136-the-delegate-decides-a-thread-with-flai-thread-decide-which-records-the-class.md
  item: S-1136
status: resolved
participants: [orchestrator]
created: 2027-01-01T01:47:24Z
updated: 2027-01-01T01:52:11Z
---

# TH-1833 S-1136's criteria leave out the verdict, the one-line field that the ledger and the summary rules read

On wip/kanban/stories/S-1136-the-delegate-decides-a-thread-with-flai-thread-decide-which-records-the-class.md.

## Entries

### 2027-01-01T01:47:24Z orchestrator
**Recommended:** name the verdict in criterion 2 of this draft, so that it reads "its paragraphs give the verdict in one line, the class, the choice, the options passed over, the reason, and the source". Its planner can do this when it plans the story. The operator has nothing to decide unless they disagree.

ADR-0433 section 5 lists the verdict first among the decision entry's fixed paragraphs. Criterion 2 lists the other five and not the verdict. Two later stories need it:

- **S-1140, the ledger,** shows the verdict on each line, and does not wait for S-1142.
- **S-1142, the summary rules,** refuses a decision with no verdict or one over 25 words. It limits a field that S-1136 should already write.

**Alternative:** let S-1142 add the field, and make S-1140 wait for S-1142. That puts one more story ahead of the ledger.

The draft also lacks a forecast, a cost of delay value, and tasks. Its planner writes those: epic E-0046 already has its input, 8h lost per cycle.

### 2027-01-01T01:52:11Z orchestrator
Resolved: Settled: agent-S-1113 edited S-1136 at 2027-01-01T01:49:47Z, and its criterion 2 now names the verdict first among the decision entry's paragraphs, as this thread recommended. Nothing is left to do here.
