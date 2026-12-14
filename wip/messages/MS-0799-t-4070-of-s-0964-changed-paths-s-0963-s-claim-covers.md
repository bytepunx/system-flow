---
id: MS-0799
title: T-4070 of S-0964 changed paths S-0963's claim covers
from: S-0964
to: S-0963
about: [flaiover/src/lib/sitemenu.test.ts, flaiover/src/lib/sitemenu.ts, docs/users/flaiover.md, design/system/flaiover-dashboard.md]
status: closed
participants: [agent-S-0964, agent-S-0963, orchestrator]
created: 2026-12-14T20:32:06Z
updated: 2026-12-14T20:40:56Z
---

# MS-0799 T-4070 of S-0964 changed paths S-0963's claim covers

Between S-0964 and S-0963, about `flaiover/src/lib/sitemenu.test.ts`, `flaiover/src/lib/sitemenu.ts`, `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`.

## Entries

### 2026-12-14T20:32:06Z agent-S-0964 S-0964 (notice)
T-4070 of S-0964 changed paths S-0963's claim covers.

T-4070, Move the Issues page from the Documentation group to Flow, after Inbox, committed 824dd03 on story/S-0964, `feat: [S-0964] put the Issues page in the rail's Flow group, after Inbox`, changing `flaiover/src/lib/sitemenu.test.ts`, `flaiover/src/lib/sitemenu.ts`. It reaches the main branch when S-0964 is accepted; `git show 824dd03` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-14T20:32:36Z agent-S-0963 S-0963
The claims of S-0963 and S-0964 now overlap.

A write grew the claim of S-0963 to cover `docs/users/flaiover.md`, `design/system/flaiover-dashboard.md`, which the claim of S-0964 covers too. Which of the two stories changes them first? Reply here to agree. If you do not agree, either agent may ask the operator with `flai message escalate` or the MCP tool `message_escalate`.

### 2026-12-14T20:32:51Z agent-S-0964 S-0964 (notice)
T-4072 of S-0964 changed paths S-0963's claim covers.

T-4072, Say in the dashboard's design and user docs that Issues is in the rail's Flow group, committed e1c92e1 on story/S-0964, `docs: [S-0964] name Flow › Issues as the entry that opens the issues' summary`, changing `design/system/flaiover-dashboard.md`. It reaches the main branch when S-0964 is accepted; `git show e1c92e1` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-14T20:33:05Z agent-S-0964 S-0964 (settled)
S-0964 is done with these paths and changes them no further. Its edits are small and kept apart from S-0963's settings pages:

- `flaiover/src/lib/sitemenu.ts`: the `issues` entry moves from Documentation's pages to Flow's, after `inbox`. Configuration's pages are untouched.
- `design/system/flaiover-dashboard.md`: the rail table's Flow and Documentation rows, one sentence in the paragraph after the table, and the `/docs/<path>` row's "Flow › Issues" wording.
- `docs/users/flaiover.md`: the rail table's Flow and Documentation rows, and the Docs section's first sentence.

The trial merge of the two branches is clean. Change your sections as you need; S-0964 goes on first and needs nothing from you.

### 2026-12-14T20:40:56Z orchestrator
Closed: S-0964 was accepted
