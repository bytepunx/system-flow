---
id: MS-0991
title: "S-1054 holds S-1092 on overlap alone: may S-1092 start beside it?"
from: S-1092
to: S-1054
about: [design/system/flaiover-dashboard.md]
status: open
participants: [flai]
created: 2026-12-30T13:13:41Z
updated: 2026-12-30T13:13:41Z
---

# MS-0991 S-1054 holds S-1092 on overlap alone: may S-1092 start beside it?

Between S-1092 and S-1054, about `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-30T13:13:41Z flai S-1092
S-1054 holds S-1092 on overlap alone: may S-1092 start beside it?

S-1092, "Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict", is ready, and its claim overlaps S-1054's on `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0551](../../../design/issues/I-0551-every-host-api-story-appends-to-the-same-last-lines-of-writetables-required.md), "Every host API story appends to the same last lines of writeTables, REQUIRED_METHODS, METHOD_RELEASES, and Examples, so each acceptance sends the next one back from validate on a rebase conflict", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1054 --remove <path>`, or on the task that names the path, if S-1054 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0991 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1092 can start.
3. Reply with `message_reply` saying why the hold stands: S-1092 waits until S-1054 moves to review, is cancelled, or is sent back.
