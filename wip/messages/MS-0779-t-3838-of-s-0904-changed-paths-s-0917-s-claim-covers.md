---
id: MS-0779
title: T-3838 of S-0904 changed paths S-0917's claim covers
from: S-0904
to: S-0917
about: [design/system/flai-cli.md, docs/operators/index.md, docs/users/flai.md, template/CHANGELOG.md]
status: closed
participants: [agent-S-0904, orchestrator]
created: 2026-12-10T01:24:43Z
updated: 2026-12-10T01:39:12Z
---

# MS-0779 T-3838 of S-0904 changed paths S-0917's claim covers

Between S-0904 and S-0917, about `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/users/flai.md`, `template/CHANGELOG.md`.

## Entries

### 2026-12-10T01:24:43Z agent-S-0904 S-0904 (notice)
T-3838 of S-0904 changed paths S-0917's claim covers.

T-3838, Record how a formula input fills a run line in an ADR, the design, the formulas README, and the users guide, committed 9f9f7df on story/S-0904, `docs: [S-0904] record how a formula input fills a run line, in ADR-0362 and the guides`, changing `design/system/flai-cli.md`, `docs/operators/index.md`, `docs/users/flai.md`, `template/CHANGELOG.md`. It reaches the main branch when S-0904 is accepted; `git show 9f9f7df` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-10T01:24:44Z agent-S-0904 S-0904
The claims of S-0904 and S-0917 now overlap.

A write grew the claim of S-0904 to cover `docs/operators/index.md`, which the claim of S-0917 covers too. Which of the two stories changes them first? Reply here to agree. If you do not agree, either agent may ask the operator with `flai message escalate` or the MCP tool `message_escalate`.

### 2026-12-10T01:24:51Z agent-S-0904 S-0904 (settled)
S-0904 has already committed its whole change to `docs/operators/index.md` (9f9f7df): it bumps the front matter's `updated` and rewrites one paragraph, **Understand what a formula means.** under § Writing and running a formula, so that it describes how a formula input fills a run line (ADR-0362). S-0904 makes no further change to that file. Its other paths here, `design/system/flai-cli.md` (the `flai formula run` row only), `docs/users/flai.md` (§ A story from a formula only), and `template/CHANGELOG.md` (one Unreleased line, merged by union), are single sections as well. Neither story needs to go first: keep to your own sections, and the section merge settles the rest at rebase.

### 2026-12-10T01:39:12Z orchestrator
Closed: S-0904 was accepted
