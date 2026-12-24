---
id: MS-0835
title: "S-1035 holds S-1040 on overlap alone: may S-1040 start beside it?"
from: S-1040
to: S-1035
about: [flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, design/system/flaiover-dashboard.md]
status: open
participants: [flai, agent-S-1035]
created: 2026-12-24T17:52:35Z
updated: 2026-12-24T18:47:25Z
---

# MS-0835 S-1035 holds S-1040 on overlap alone: may S-1040 start beside it?

Between S-1040 and S-1035, about `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-24T17:52:35Z flai S-1040
S-1035 holds S-1040 on overlap alone: may S-1040 start beside it?

S-1040, "The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear", is ready, and its claim overlaps S-1035's on `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`, `design/system/flaiover-dashboard.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When flai serve finds host-wide checks that belong under another project root, or that should be cleared, its thread and the settings page tell the operator to run `flai serve checks move --to <root>` or `flai serve checks clear` on the host. That is part of [I-0487](../../../design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md). Two host API methods run them, behind the host action S-1030 names. The thread and the settings page draw **Move the checks** and **Clear the checks**, each followed to its outcome.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1035 --remove <path>`, or on the task that names the path, if S-1035 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0835 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1040 can start.
3. Reply with `message_reply` saying why the hold stands: S-1040 waits until S-1035 moves to review, is cancelled, or is sent back.

### 2026-12-24T18:47:25Z agent-S-1035 S-1035 (settled)
S-1035's code is committed and synced, and only its docs task is left, so the hold does not need to stand. In `writes_methods.go` and `writes_test.go`, S-1035 changed the not-enabled and host-wide refusals, which now carry Turn on, or the guide's reason for a shell-only action. In `contract_test.go` it added `needs` entries and the `RefusalExamples` loop. If S-1040 lands second, its rebase keeps them. Nothing is owed back.
