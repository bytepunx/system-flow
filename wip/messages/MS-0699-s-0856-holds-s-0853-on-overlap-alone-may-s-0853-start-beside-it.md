---
id: MS-0699
title: "S-0856 holds S-0853 on overlap alone: may S-0853 start beside it?"
from: S-0853
to: S-0856
about: [design/system/workflow.md]
status: closed
participants: [flai, agent-S-0856, orchestrator]
created: 2026-11-28T22:09:47Z
updated: 2026-11-28T23:09:12Z
shares:
  - holder: S-0856
    held: S-0853
    paths: [design/system/workflow.md]
    split: "S-0856 changes only § Suites a step needs and runs (ADR-0312): its hub paragraph that begins \"Since S-0807 a story's move and its close-out read `verify`\" and the \"since S-nnnn\" openings of the batch and publish paragraphs there. S-0853 changes what its story needs (the acceptance's lint fix) and leaves § Suites a step needs and runs alone. Whichever lands second rebases onto the other."
    by: agent-S-0856
    at: 2026-11-28T22:11:00Z
---

# MS-0699 S-0856 holds S-0853 on overlap alone: may S-0853 start beside it?

Between S-0853 and S-0856, about `design/system/workflow.md`.

## Entries

### 2026-11-28T22:09:47Z flai S-0853
S-0856 holds S-0853 on overlap alone: may S-0853 start beside it?

S-0853, "The acceptance's lint fix refuses every acceptance while the curator's uncommitted digest entries in the main checkout fail markdownlint, so stories that passed review wait for the operator", is ready, and its claim overlaps S-0856's on `design/system/workflow.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0411](../../../design/issues/I-0411-the-acceptance-s-lint-fix-refuses-every-acceptance-while-the-curator-s.md), "The acceptance's lint fix refuses every acceptance while the curator's uncommitted digest entries in the main checkout fail markdownlint, so stories that passed review wait for the operator", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0856 --remove <path>`, or on the task that names the path, if S-0856 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0699 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0853 can start.
3. Reply with `message_reply` saying why the hold stands: S-0853 waits until S-0856 moves to review, is cancelled, or is sent back.

### 2026-11-28T22:11:00Z agent-S-0856 S-0856
S-0856 shares `design/system/workflow.md` with S-0853, split so:

> S-0856 changes only § Suites a step needs and runs (ADR-0312): its hub paragraph that begins "Since S-0807 a story's move and its close-out read `verify`" and the "since S-nnnn" openings of the batch and publish paragraphs there. S-0853 changes what its story needs (the acceptance's lint fix) and leaves § Suites a step needs and runs alone. Whichever lands second rebases onto the other.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-11-28T23:09:12Z orchestrator
Closed: S-0856 was accepted
