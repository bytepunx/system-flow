---
id: D-0841
title: "When the operator moves a story in progress back to ready while its agent works, the agent takes it as a pause: it finishes and commits the task in hand, starts no other, and ends"
kind: decision
sources: [S-1098, TH-1776, S-1100, TH-1778]
topics: [workflow, agents, all]
paths: [design/system/workflow.md, design/conventions/work-management.md]
date: 2026-12-31
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0841 When the operator moves a story in progress back to ready while its agent works, the agent takes it as a pause: it finishes and commits the task in hand, starts no other, and ends

The operator may move a story from in-progress to ready ([ADR-0055](../adrs/0055-a-story-moves-back-one-column-from-ready-in-progress-review-or-cancelled-and.md)). The design says where the story then stands in the ready order. It does not say what an agent already working on the story does.

S-1098's agent met this, from its Decisions (`wip/archive/agents/S-1098.md`):

> alex moved S-1098 from in-progress to ready on 2026-12-30 at 15:05Z, just after lowering the in-progress limit to 2. That was taken as a pause, so the agent stopped after T-4738; it went on once alex answered TH-1776 and flai serve started it.

The move came at 15:05:48Z, with no reason given. The agent took up T-4738 seconds later, closed it at 15:27:32Z, and started neither of the two tasks left. The operator answered TH-1776 the next day, at 2026-12-31T04:35:38Z. The agent moved the story to in-progress again at 04:38:43Z and finished it.

S-1100's agent did the same after a move in the same minute, from its Decisions (`wip/archive/agents/S-1100.md`):

> alex moved the story to `ready` on 2026-12-30T15:05:49Z while its agent ran. The agent committed T-4746's tested work and ended rather than pull it back, since the operator orders the board and in progress was full. It was pulled again on 2026-12-31, once TH-1778 was answered.

So the agent does not move the story back to in-progress itself, since that would undo the operator's move and pass the limit they set. It leaves its work committed and its narrative's next steps true, for the run that takes the story up again.

This is the reading of two agents, and the operator accepted both stories. To end the run at once, the operator stops the agent ([ADR-0058](../adrs/0058-the-agent-host-action-lets-the-dashboard-stop-a-story-s-agent-and-a-stop.md)).

Sources: S-1098, TH-1776, S-1100, TH-1778.
