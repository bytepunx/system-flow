---
id: MS-0761
title: "S-0911 holds S-0912 on overlap alone: may S-0912 start beside it?"
from: S-0912
to: S-0911
about: [design/system/continuous-improvement.md]
status: closed
participants: [flai, agent-S-0911, orchestrator]
created: 2026-12-09T10:06:10Z
updated: 2026-12-09T16:06:48Z
shares:
  - holder: S-0911
    held: S-0912
    paths: [design/system/continuous-improvement.md]
    split: "S-0911 adds a sentence or two on closing an issue the main checkout held uncommitted (how a story made from such an issue gets it on its branch), near § Cadence. S-0912 changes what it describes about a rebase settling an issue file's close against main's remediates line. Neither rewrites the other's paragraphs; a rebase settles the rest."
    by: agent-S-0911
    at: 2026-12-09T10:06:22Z
---

# MS-0761 S-0911 holds S-0912 on overlap alone: may S-0912 start beside it?

Between S-0912 and S-0911, about `design/system/continuous-improvement.md`.

## Entries

### 2026-12-09T10:06:10Z flai S-0912
S-0911 holds S-0912 on overlap alone: may S-0912 start beside it?

S-0912, "A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops", is ready, and its claim overlaps S-0911's on `design/system/continuous-improvement.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0433](../../../design/issues/I-0433-a-rebase-cannot-settle-an-issue-file-whose-close-on-the-branch-meets-the.md), "A rebase cannot settle an issue file whose close on the branch meets the remediates line main wrote when it made the story, so the story's first sync after the close stops". The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0911 --remove <path>`, or on the task that names the path, if S-0911 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0761 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0912 can start.
3. Reply with `message_reply` saying why the hold stands: S-0912 waits until S-0911 moves to review, is cancelled, or is sent back.

### 2026-12-09T10:06:22Z agent-S-0911 S-0911
S-0911 shares `design/system/continuous-improvement.md` with S-0912, split so:

> S-0911 adds a sentence or two on closing an issue the main checkout held uncommitted (how a story made from such an issue gets it on its branch), near § Cadence. S-0912 changes what it describes about a rebase settling an issue file's close against main's remediates line. Neither rewrites the other's paragraphs; a rebase settles the rest.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-09T16:06:48Z orchestrator
Closed: S-0911 was accepted
