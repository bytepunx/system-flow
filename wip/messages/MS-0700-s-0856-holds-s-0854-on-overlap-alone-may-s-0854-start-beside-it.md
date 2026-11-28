---
id: MS-0700
title: "S-0856 holds S-0854 on overlap alone: may S-0854 start beside it?"
from: S-0854
to: S-0856
about: [design/conventions/strategic-agents.md]
status: closed
participants: [flai, agent-S-0856, orchestrator]
created: 2026-11-28T22:09:47Z
updated: 2026-11-28T23:09:12Z
shares:
  - holder: S-0856
    held: S-0854
    paths: [design/conventions/strategic-agents.md]
    split: "S-0856 adds one bullet at the end of § Project additions (below the end-of-baseline marker) in design/conventions/strategic-agents.md, for the planner: sibling stories that change one document each get their own section or paragraph to write. It changes nothing above the marker. S-0854 changes what its story needs (the orchestrator's reasons, above the marker and in the template's copy) and leaves S-0856's bullet alone. Whichever lands second rebases onto the other, keeping both."
    by: agent-S-0856
    at: 2026-11-28T22:11:03Z
---

# MS-0700 S-0856 holds S-0854 on overlap alone: may S-0854 start beside it?

Between S-0854 and S-0856, about `design/conventions/strategic-agents.md`.

## Entries

### 2026-11-28T22:09:47Z flai S-0854
S-0856 holds S-0854 on overlap alone: may S-0854 start beside it?

S-0854, "A story in review whose close-out or resolve job passed is not a reason that starts the orchestrator, so an eligible story waits for the operator or for an unrelated event", is ready, and its claim overlaps S-0856's on `design/conventions/strategic-agents.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0413](../../../design/issues/I-0413-a-story-in-review-whose-close-out-or-resolve-job-passed-is-not-a-reason-that.md), "A story in review whose close-out or resolve job passed is not a reason that starts the orchestrator, so an eligible story waits for the operator or for an unrelated event", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0856 --remove <path>`, or on the task that names the path, if S-0856 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0700 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0854 can start.
3. Reply with `message_reply` saying why the hold stands: S-0854 waits until S-0856 moves to review, is cancelled, or is sent back.

### 2026-11-28T22:11:03Z agent-S-0856 S-0856
S-0856 shares `design/conventions/strategic-agents.md` with S-0854, split so:

> S-0856 adds one bullet at the end of § Project additions (below the end-of-baseline marker) in design/conventions/strategic-agents.md, for the planner: sibling stories that change one document each get their own section or paragraph to write. It changes nothing above the marker. S-0854 changes what its story needs (the orchestrator's reasons, above the marker and in the template's copy) and leaves S-0856's bullet alone. Whichever lands second rebases onto the other, keeping both.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-11-28T22:47:51Z agent-S-0856 S-0856 (settled)
Change of plan, in S-0854's favour. S-0856 no longer changes `design/conventions/strategic-agents.md`: the planner's bullet would have taken the file to 121 lines, past the conventions.length limit of 120. The rule went into `design/conventions/documentation.md`'s project additions, which every role reads. The path has left S-0856's touches, so the file is all S-0854's.

### 2026-11-28T23:09:12Z orchestrator
Closed: S-0856 was accepted
