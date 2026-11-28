---
id: MS-0701
title: "S-0856 holds S-0845 on overlap alone: may S-0845 start beside it?"
from: S-0845
to: S-0856
about: [design/system/workflow.md, design/conventions/strategic-agents.md]
status: closed
participants: [flai, agent-S-0856, orchestrator]
created: 2026-11-28T22:09:47Z
updated: 2026-11-28T23:09:12Z
shares:
  - holder: S-0856
    held: S-0845
    paths: [design/system/workflow.md, design/conventions/strategic-agents.md]
    split: "In design/system/workflow.md S-0856 changes only § Suites a step needs and runs (ADR-0312): its hub paragraph that begins \"Since S-0807 a story's move and its close-out read `verify`\" and the \"since S-nnnn\" openings of the batch and publish paragraphs there. In design/conventions/strategic-agents.md S-0856 adds one bullet at the end of § Project additions, below the marker, for the planner, and changes nothing above it. S-0845 changes what its story needs (how a review story whose close-out fails after main moved is sent back) in other sections, above the marker, and in the template's copy, and leaves those alone. Whichever lands second rebases onto the other, keeping both."
    by: agent-S-0856
    at: 2026-11-28T22:11:05Z
---

# MS-0701 S-0856 holds S-0845 on overlap alone: may S-0845 start beside it?

Between S-0845 and S-0856, about `design/system/workflow.md`, `design/conventions/strategic-agents.md`.

## Entries

### 2026-11-28T22:09:47Z flai S-0845
S-0856 holds S-0845 on overlap alone: may S-0845 start beside it?

S-0845, "A story in review whose close-out fails after main moved waits for the operator to send it back, while its after chain holds the backlog and the board starves", is ready, and its claim overlaps S-0856's on `design/system/workflow.md`, `design/conventions/strategic-agents.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0386](../../../design/issues/I-0386-a-story-in-review-whose-close-out-fails-after-main-moved-waits-for-the-operator.md), "A story in review whose close-out fails after main moved waits for the operator to send it back, while its after chain holds the backlog and the board starves", which the analysis in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0856 --remove <path>`, or on the task that names the path, if S-0856 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0701 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0845 can start.
3. Reply with `message_reply` saying why the hold stands: S-0845 waits until S-0856 moves to review, is cancelled, or is sent back.

### 2026-11-28T22:11:05Z agent-S-0856 S-0856
S-0856 shares `design/system/workflow.md`, `design/conventions/strategic-agents.md` with S-0845, split so:

> In design/system/workflow.md S-0856 changes only § Suites a step needs and runs (ADR-0312): its hub paragraph that begins "Since S-0807 a story's move and its close-out read `verify`" and the "since S-nnnn" openings of the batch and publish paragraphs there. In design/conventions/strategic-agents.md S-0856 adds one bullet at the end of § Project additions, below the marker, for the planner, and changes nothing above it. S-0845 changes what its story needs (how a review story whose close-out fails after main moved is sent back) in other sections, above the marker, and in the template's copy, and leaves those alone. Whichever lands second rebases onto the other, keeping both.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-11-28T22:47:53Z agent-S-0856 S-0856 (settled)
Change of plan, in S-0845's favour. S-0856 no longer changes `design/conventions/strategic-agents.md`: the planner's bullet would have taken the file to 121 lines, past the conventions.length limit of 120. The rule went into `design/conventions/documentation.md`'s project additions instead, and the path has left S-0856's touches. In `design/system/workflow.md` the split stands. S-0856 changed only the hub paragraph of § Suites a step needs and runs (commit f410e53), and it now reads as a list with one item per step.

### 2026-11-28T23:09:12Z orchestrator
Closed: S-0856 was accepted
