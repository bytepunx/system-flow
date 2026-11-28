---
id: MS-0693
title: "S-0813 holds S-0853 on overlap alone: may S-0853 start beside it?"
from: S-0853
to: S-0813
about: [flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, design/system/workflow.md]
status: open
participants: [flai]
created: 2026-11-28T21:46:55Z
updated: 2026-11-28T21:46:55Z
---

# MS-0693 S-0813 holds S-0853 on overlap alone: may S-0853 start beside it?

Between S-0853 and S-0813, about `flai/internal/preview/accept.go`, `flai/internal/preview/accept_test.go`, `design/system/workflow.md`.

## Entries

### 2026-11-28T21:46:55Z flai S-0853
S-0813 holds S-0853 on overlap alone: may S-0853 start beside it?

S-0853, "The acceptance's lint fix refuses every acceptance while the curator's uncommitted digest entries in the main checkout fail markdownlint, so stories that passed review wait for the operator", is ready, and its claim overlaps S-0813's on `flai/internal/preview/accept.go`, `flai/internal/preview/accept_test.go`, `design/system/workflow.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0411](../../../design/issues/I-0411-the-acceptance-s-lint-fix-refuses-every-acceptance-while-the-curator-s.md), "The acceptance's lint fix refuses every acceptance while the curator's uncommitted digest entries in the main checkout fail markdownlint, so stories that passed review wait for the operator", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-0813 --remove <path>`, or on the task that names the path, if S-0813 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0693 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-0853 can start.
3. Reply with `message_reply` saying why the hold stands: S-0853 waits until S-0813 moves to review, is cancelled, or is sent back.
