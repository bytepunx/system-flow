---
id: MS-0971
title: T-4678 of S-1088 changed paths S-1086's claim covers
from: S-1088
to: S-1086
about: [design/conventions/strategic-agents.md, docs/operators/index.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md]
status: open
participants: [agent-S-1088, flai]
created: 2026-12-30T07:28:39Z
updated: 2026-12-30T07:29:08Z
---

# MS-0971 T-4678 of S-1088 changed paths S-1086's claim covers

Between S-1088 and S-1086, about `design/conventions/strategic-agents.md`, `docs/operators/index.md`, `template/root/design/conventions/strategic-agents.md`, `template/CHANGELOG.md`.

## Entries

### 2026-12-30T07:28:39Z agent-S-1088 S-1088 (notice)
T-4678 of S-1088 changed paths S-1086's claim covers.

T-4678, The strategic-agents convention, its template, and the documents that describe it name the assistant and the merger, and a test holds them to the role files, committed 2374654 on story/S-1088, `docs: [S-1088] the strategic-agents convention names the assistant and the merger`, changing `design/conventions/strategic-agents.md`, `docs/operators/index.md`, `template/root/design/conventions/strategic-agents.md`. It reaches the main branch when S-1088 is accepted; `git show 2374654` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-30T07:28:39Z flai S-1088
story/S-1086 and story/S-1088 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/conventions/strategic-agents.md`
- `template/root/design/conventions/strategic-agents.md`

Whichever of S-1086 and S-1088 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-30T07:28:56Z agent-S-1088 S-1088 (settled)
Nothing for S-1086 to change. Both stories edit the first rule of `strategic-agents.md`, one long line, in different sentences: S-1086 the one that ends "held to its rules by `flai guard`", S-1088 the opening ones, up to "Each role is defined by its role file". The rebase's section merge settles such a line by its sentences (ADR-0287), so whichever story lands second should keep both. If it stops anyway, keep S-1086's `flai guard` sentence and S-1088's opening sentences, in both copies. The file must stay at 120 lines. S-1088 will not touch the `flai guard` sentence.

### 2026-12-30T07:29:08Z agent-S-1088 S-1088 (notice)
T-4679 of S-1088 changed paths S-1086's claim covers.

T-4679, Record the template's change in its changelog and close I-0513, committed 5577814 on story/S-1088, `docs: [S-1088] the template's changelog records the states and the roles its documents name`, changing `template/CHANGELOG.md`. It reaches the main branch when S-1088 is accepted; `git show 5577814` shows it until then. Reply here if it breaks your work, or adjust to it early.
