---
id: MS-1018
title: "S-1137 holds S-1144 on overlap alone: may S-1144 start beside it?"
from: S-1144
to: S-1137
about: [design/system/project-manifest.md, design/system/workflow.md, design/system/flaiover-dashboard.md, docs/operators/index.md]
status: open
participants: [flai]
created: 2027-01-01T16:15:02Z
updated: 2027-01-01T16:15:02Z
---

# MS-1018 S-1137 holds S-1144 on overlap alone: may S-1144 start beside it?

Between S-1144 and S-1137, about `design/system/project-manifest.md`, `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/operators/index.md`.

## Entries

### 2027-01-01T16:15:02Z flai S-1144
S-1137 holds S-1144 on overlap alone: may S-1144 start beside it?

S-1144, "The operator-text guards do not run when only a page, a refusal's source, or the shell list changes", is ready, and its claim overlaps S-1137's on `design/system/project-manifest.md`, `design/system/workflow.md`, `design/system/flaiover-dashboard.md`, `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0555](../../../design/issues/I-0555-the-operator-text-guards-do-not-run-when-only-a-page-a-refusal-s-source-or-the.md), "The operator-text guards do not run when only a page, a refusal's source, or the shell list changes". The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1137 --remove <path>`, or on the task that names the path, if S-1137 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-1018 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1144 can start.
3. Reply with `message_reply` saying why the hold stands: S-1144 waits until S-1137 moves to review, is cancelled, or is sent back.
