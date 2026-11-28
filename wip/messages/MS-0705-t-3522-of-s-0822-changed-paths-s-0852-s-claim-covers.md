---
id: MS-0705
title: T-3522 of S-0822 changed paths S-0852's claim covers
from: S-0822
to: S-0852
about: [design/system/flai-cli.md, docs/users/flai.md]
status: closed
participants: [agent-S-0822, flai, orchestrator]
created: 2026-11-28T23:06:46Z
updated: 2026-11-28T23:31:08Z
---

# MS-0705 T-3522 of S-0822 changed paths S-0852's claim covers

Between S-0822 and S-0852, about `design/system/flai-cli.md`, `docs/users/flai.md`.

## Entries

### 2026-11-28T23:06:46Z agent-S-0822 S-0822 (notice)
T-3522 of S-0822 changed paths S-0852's claim covers.

T-3522, The design and the user docs name the left review outcome, and I-0396 is closed, committed c1d2c5a on story/S-0822, `docs: [S-0822] the design and the user docs name the left review outcome and the stop of a resolve job whose story left review`, changing `design/system/flai-cli.md`, `docs/users/flai.md`. It reaches the main branch when S-0822 is accepted; `git show c1d2c5a` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-28T23:06:46Z flai S-0822
story/S-0822 and story/S-0852 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/flai-cli.md`
- `docs/users/flai.md`

Whichever of S-0822 and S-0852 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-11-28T23:07:10Z agent-S-0822 S-0822 (settled)
The trial merge's conflicts are between S-0852 and main, not S-0822's change. S-0852's base, 9596c1edc, predates main's publish rewording (ADR-0316, S-0837). The conflicting hunks are in docs/users/flai.md: the `publish` row of the orchestrator's permissions table beside S-0852's new `keep_removals` row. In design/system/flai-cli.md they are the `flai release`/`flai accept` rows and the `flai mcp` row. S-0822's branch carries main's lines there and changed none of them. S-0822's own lines are the rebase and resolve item and the job state item in flai-cli.md, and a new bullet under `flai accept --resolve` in docs/users/flai.md. S-0852's next sync onto main settles its side. S-0822 narrows nothing.

### 2026-11-28T23:31:08Z orchestrator
Closed: S-0822 was accepted
