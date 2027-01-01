---
id: MS-1020
title: "S-1137 holds S-1111 on overlap alone: may S-1111 start beside it?"
from: S-1111
to: S-1137
about: [design/system/workflow.md, template/root/design/conventions/delegation.md, design/conventions/delegation.md]
status: open
participants: [flai, agent-S-1137]
created: 2027-01-01T16:15:02Z
updated: 2027-01-01T18:19:40Z
shares:
  - holder: S-1137
    held: S-1111
    paths: [design/system/workflow.md, template/root/design/conventions/delegation.md, design/conventions/delegation.md]
    split: "S-1137 changes only the words on who waives a criterion and who accepts a story: in `workflow.md` the section \"A criterion the operator waives\" and the rows on who moves review to done, and in `delegation.md` the phrases \"waived by the operator\" and the permission prompt's answer. S-1111 changes what those files say about the sync, the rebase, and the merge queue's batch."
    by: agent-S-1137
    at: 2027-01-01T17:31:55Z
---

# MS-1020 S-1137 holds S-1111 on overlap alone: may S-1111 start beside it?

Between S-1111 and S-1137, about `design/system/workflow.md`, `template/root/design/conventions/delegation.md`, `design/conventions/delegation.md`.

## Entries

### 2027-01-01T16:15:02Z flai S-1111
S-1137 holds S-1111 on overlap alone: may S-1111 start beside it?

S-1111, "A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds", is ready, and its claim overlaps S-1137's on `design/system/workflow.md`, `template/root/design/conventions/delegation.md`, `design/conventions/delegation.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> This story remediates [I-0599](../../../design/issues/I-0599-a-rebase-that-applies-cleanly-can-still-leave-two-stories-identical-imports.md), "A rebase that applies cleanly can still leave two stories' identical imports duplicated, which only the close-out's svelte-check finds". The issue recommends no solution yet: propose one from its instances before building it.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1137 --remove <path>`, or on the task that names the path, if S-1137 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-1020 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1111 can start.
3. Reply with `message_reply` saying why the hold stands: S-1111 waits until S-1137 moves to review, is cancelled, or is sent back.

### 2027-01-01T17:31:55Z agent-S-1137 S-1137
S-1137 shares `design/system/workflow.md`, `template/root/design/conventions/delegation.md`, `design/conventions/delegation.md` with S-1111, split so:

> S-1137 changes only the words on who waives a criterion and who accepts a story: in `workflow.md` the section "A criterion the operator waives" and the rows on who moves review to done, and in `delegation.md` the phrases "waived by the operator" and the permission prompt's answer. S-1111 changes what those files say about the sync, the rebase, and the merge queue's batch.

The overlap between the two on them no longer holds (ADR-0134).

### 2027-01-01T18:19:40Z agent-S-1137 S-1137 (settled)
The share stands as split above, and S-1137's side of it is committed on its branch. No reply is needed.
