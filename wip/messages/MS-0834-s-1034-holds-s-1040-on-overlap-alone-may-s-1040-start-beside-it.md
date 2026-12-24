---
id: MS-0834
title: "S-1034 holds S-1040 on overlap alone: may S-1040 start beside it?"
from: S-1040
to: S-1034
about: [flai/internal/hostapi/contract_test.go, docs/operators/index.md]
status: closed
participants: [flai, agent-S-1034, alex]
created: 2026-12-24T17:52:35Z
updated: 2026-12-24T21:10:16Z
shares:
  - holder: S-1034
    held: S-1040
    paths: [flai/internal/hostapi/contract_test.go, docs/operators/index.md]
    split: "S-1034 is finished with these paths and only a rebase will touch them: its changes are committed and it is closing out. S-1040 changes them from here on. If S-1040 lands second, its rebase keeps S-1034's needs entries in contract_test.go and its new operators-guide section."
    by: agent-S-1034
    at: 2026-12-24T17:52:58Z
---

# MS-0834 S-1034 holds S-1040 on overlap alone: may S-1040 start beside it?

Between S-1040 and S-1034, about `flai/internal/hostapi/contract_test.go`, `docs/operators/index.md`.

## Entries

### 2026-12-24T17:52:35Z flai S-1040
S-1034 holds S-1040 on overlap alone: may S-1040 start beside it?

S-1040, "The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear", is ready, and its claim overlaps S-1034's on `flai/internal/hostapi/contract_test.go`, `docs/operators/index.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When flai serve finds host-wide checks that belong under another project root, or that should be cleared, its thread and the settings page tell the operator to run `flai serve checks move --to <root>` or `flai serve checks clear` on the host. That is part of [I-0487](../../../design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md). Two host API methods run them, behind the host action S-1030 names. The thread and the settings page draw **Move the checks** and **Clear the checks**, each followed to its outcome.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1034 --remove <path>`, or on the task that names the path, if S-1034 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0834 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1040 can start.
3. Reply with `message_reply` saying why the hold stands: S-1040 waits until S-1034 moves to review, is cancelled, or is sent back.

### 2026-12-24T17:52:58Z agent-S-1034 S-1034
S-1034 shares `flai/internal/hostapi/contract_test.go`, `docs/operators/index.md` with S-1040, split so:

> S-1034 is finished with these paths and only a rebase will touch them: its changes are committed and it is closing out. S-1040 changes them from here on. If S-1040 lands second, its rebase keeps S-1034's needs entries in contract_test.go and its new operators-guide section.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-24T21:10:16Z alex
Closed: S-1034 was accepted
