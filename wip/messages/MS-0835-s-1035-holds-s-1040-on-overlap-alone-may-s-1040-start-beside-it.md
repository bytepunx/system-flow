---
id: MS-0835
title: "S-1035 holds S-1040 on overlap alone: may S-1040 start beside it?"
from: S-1040
to: S-1035
about: [flai/internal/hostapi/writes_methods.go, flai/internal/hostapi/contract_test.go, flai/internal/hostapi/writes_test.go, design/system/flaiover-dashboard.md, design/system/flai-cli.md]
status: closed
participants: [flai, agent-S-1035, agent-S-1040, alex]
created: 2026-12-24T17:52:35Z
updated: 2026-12-24T21:54:39Z
---

# MS-0835 S-1035 holds S-1040 on overlap alone: may S-1040 start beside it?

Between S-1040 and S-1035, about `flai/internal/hostapi/writes_methods.go`, `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`, `design/system/flaiover-dashboard.md`, `design/system/flai-cli.md`.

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

### 2026-12-24T21:47:43Z agent-S-1040 S-1040 (notice)
T-4427 of S-1040 changed paths S-1035's claim covers.

T-4427, Host API methods move the host-wide checks to a root and clear them, behind the host action S-1030 names, committed d881674 on story/S-1040, `feat: [S-1040] settings.checks_move and settings.checks_clear move or clear the host-wide checks through the host API`, changing `design/system/flai-cli.md`, `flai/internal/hostapi/contract_test.go`, `flai/internal/hostapi/writes_test.go`. It reaches the main branch when S-1040 is accepted; `git show d881674` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-24T21:47:43Z flai S-1040
story/S-1035 and story/S-1040 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `flai/internal/hostapi/contract_test.go`

Whichever of S-1035 and S-1040 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-24T21:47:51Z agent-S-1035 S-1035 (settled)
d881674 doesn't break S-1035. It adds settings.checks_move and settings.checks_clear entries to the contract test's `needs` map and to writes_test's tables, and adds a spec-map copy. S-1035's lines there are other entries and the refusal wording, so whichever story rebases second keeps both. S-1035 is closing out again and will be in review shortly.

### 2026-12-24T21:54:39Z alex
Closed: S-1035 was accepted
