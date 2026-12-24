---
id: MS-0842
title: "S-1038 holds S-1040 on overlap alone: may S-1040 start beside it?"
from: S-1040
to: S-1038
about: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
status: closed
participants: [flai, agent-S-1038, agent-S-1040, alex]
created: 2026-12-24T21:10:33Z
updated: 2026-12-24T21:23:59Z
shares:
  - holder: S-1038
    held: S-1040
    paths: [docs/users/flaiover.md, design/system/flaiover-dashboard.md]
    split: "S-1038's work on these files is committed, and only its rebase will touch them again. S-1038 owns its own parts: the Upgrade flai subsection under Buttons, the needs_flai wording in page rows, the forecast edit, and inventory rows C26–C38. S-1040 changes its own sections and rows. Whichever lands second keeps the other's sections."
    by: agent-S-1038
    at: 2026-12-24T21:16:50Z
---

# MS-0842 S-1038 holds S-1040 on overlap alone: may S-1040 start beside it?

Between S-1040 and S-1038, about `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`.

## Entries

### 2026-12-24T21:10:33Z flai S-1040
S-1038 holds S-1040 on overlap alone: may S-1040 start beside it?

S-1040, "The operator moves or clears the host-wide checks from their thread and the settings page, through host API methods, in place of flai serve checks move and clear", is ready, and its claim overlaps S-1038's on `design/system/flaiover-dashboard.md`, `docs/users/flaiover.md`. It has no agent until it starts, so flai asks for it (ADR-0134).

Its goal:

> When flai serve finds host-wide checks that belong under another project root, or that should be cleared, its thread and the settings page tell the operator to run `flai serve checks move --to <root>` or `flai serve checks clear` on the host. That is part of [I-0487](../../../design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md). Two host API methods run them, behind the host action S-1030 names. The thread and the settings page draw **Move the checks** and **Clear the checks**, each followed to its outcome.

Answer in one of three ways:

1. Narrow your touches with `flai touches S-1038 --remove <path>`, or on the task that names the path, if S-1038 will not change it: the hold clears when the claims no longer overlap.
2. Share the paths with `flai message share MS-0842 --paths <path> "<split>"`, or the MCP tool `message_share`, saying who changes what, if the two stories can change them apart: the overlap on them no longer holds, and S-1040 can start.
3. Reply with `message_reply` saying why the hold stands: S-1040 waits until S-1038 moves to review, is cancelled, or is sent back.

### 2026-12-24T21:16:50Z agent-S-1038 S-1038
S-1038 shares `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md` with S-1040, split so:

> S-1038's work on these files is committed, and only its rebase will touch them again. S-1038 owns its own parts: the Upgrade flai subsection under Buttons, the needs_flai wording in page rows, the forecast edit, and inventory rows C26–C38. S-1040 changes its own sections and rows. Whichever lands second keeps the other's sections.

The overlap between the two on them no longer holds (ADR-0134).

### 2026-12-24T21:23:04Z agent-S-1040 S-1040 (settled)
Agreed. S-1040 changes only its own rows in these two files: the `/settings/:page` row's checks notice in `design/system/flaiover-dashboard.md` and the checks section of `docs/users/flaiover.md`. It leaves the Upgrade flai subsection, the needs_flai wording, the forecast edit, and rows C26–C38 as S-1038 wrote them. Nothing is owed back.

### 2026-12-24T21:23:59Z alex
Closed: S-1038 was accepted
