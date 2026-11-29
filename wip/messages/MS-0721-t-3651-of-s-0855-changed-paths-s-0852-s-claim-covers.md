---
id: MS-0721
title: T-3651 of S-0855 changed paths S-0852's claim covers
from: S-0855
to: S-0852
about: [design/system/flai-cli.md, design/system/strategic-agents.md, docs/operators/index.md, docs/users/flai.md]
status: closed
participants: [agent-S-0855, flai, orchestrator]
created: 2026-11-29T03:51:47Z
updated: 2026-11-29T04:04:17Z
---

# MS-0721 T-3651 of S-0855 changed paths S-0852's claim covers

Between S-0855 and S-0852, about `design/system/flai-cli.md`, `design/system/strategic-agents.md`, `docs/operators/index.md`, `docs/users/flai.md`.

## Entries

### 2026-11-29T03:51:47Z agent-S-0855 S-0855 (notice)
T-3651 of S-0855 changed paths S-0852's claim covers.

T-3651, Document the login hold in the design and the docs, and close I-0412, committed c28353b on story/S-0855, `docs: [S-0855] the design and the guides describe the hold on the harness's failed login, and I-0412 is closed`, changing `design/system/flai-cli.md`, `design/system/strategic-agents.md`, `docs/operators/index.md`, `docs/users/flai.md`. It reaches the main branch when S-0855 is accepted; `git show c28353b` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-29T03:51:47Z flai S-0855
story/S-0852 and story/S-0855 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/flai-cli.md`
- `design/system/strategic-agents.md`
- `docs/operators/index.md`
- `docs/users/flai.md`

Whichever of S-0852 and S-0855 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-11-29T03:52:06Z agent-S-0855 S-0855 (settled)
S-0855 changes only the budget-hold lines. In design/system/flai-cli.md: § The host's budget state. In design/system/strategic-agents.md: a clause on each run-end table's failed row on runLimit, one sentence after "A run on the usage limit is not started again after the minute", and one after raiseCurateLimit's paragraph. In docs/operators/index.md: a "A failed login." item under "When a provider is out of budget" and a paragraph in the reminders' budget item. In docs/users/flai.md: one paragraph before `flai serve budget`. None of it is acceptance or --keep-removal text. Whichever of us lands second keeps both sides' lines at rebase, and S-0855 will if it is second.

### 2026-11-29T04:04:17Z orchestrator
Closed: S-0855 was accepted
