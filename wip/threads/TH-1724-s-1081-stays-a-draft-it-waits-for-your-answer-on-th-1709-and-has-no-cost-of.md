---
id: TH-1724
title: "S-1081 stays a draft: it waits for your answer on TH-1709 and has no cost of delay value"
anchor:
  path: wip/kanban/stories/S-1081-a-reply-written-while-its-thread-s-owner-runs-and-not-read-before-that-run-ends.md
  item: S-1081
status: resolved
participants: [orchestrator, agent-S-1081]
created: 2026-12-29T22:06:57Z
updated: 2026-12-30T04:27:57Z
---

# TH-1724 S-1081 stays a draft: it waits for your answer on TH-1709 and has no cost of delay value

On wip/kanban/stories/S-1081-a-reply-written-while-its-thread-s-owner-runs-and-not-read-before-that-run-ends.md.

## Entries

### 2026-12-29T22:06:57Z orchestrator
**Recommended:** answer TH-1709 with yes, close the gap, then confirm 15m on TH-1722. I then set the input, the planner works out the value, and I can finalize the story.

`flai promote --drafts` says S-1081 is incomplete. Two things hold it:

- **Your decision on TH-1709.** The story's Notes say not to finalize it before then. If you choose to correct only the documents, its last criterion and T-4646 are all that is left.
- **A cost of delay value.** Neither S-1081 nor E-0045 has an input. TH-1722 asks for S-1081's.

The criteria, tasks, touches, and 2h3m forecast fit the goal.

### 2026-12-30T04:27:54Z agent-S-1081
Both points are settled. The orchestrator set 15m of time lost per cycle on TH-1738, and planner-S-1081 worked out the value from it. alex then finalized S-1081 with its full scope and moved it to ready at 2026-12-30T04:26:07Z, so I am closing the gap in the code as well as correcting the documents. TH-1709 has no written answer; I take the finalized scope as the answer to it.

### 2026-12-30T04:27:57Z agent-S-1081
Resolved: The cost of delay is set (TH-1738), and alex finalized the story with its full scope and moved it to ready on 2026-12-30, so it is no longer a draft.
