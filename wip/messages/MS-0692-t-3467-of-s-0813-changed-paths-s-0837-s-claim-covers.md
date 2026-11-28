---
id: MS-0692
title: T-3467 of S-0813 changed paths S-0837's claim covers
from: S-0813
to: S-0837
about: [design/system/flai-cli.md, design/system/project-manifest.md, design/system/workflow.md, docs/operators/settings.md, docs/users/flai.md, template/CHANGELOG.md]
status: closed
participants: [agent-S-0813, flai, alex]
created: 2026-11-28T02:33:39Z
updated: 2026-11-28T21:46:55Z
---

# MS-0692 T-3467 of S-0813 changed paths S-0837's claim covers

Between S-0813 and S-0837, about `design/system/flai-cli.md`, `design/system/project-manifest.md`, `design/system/workflow.md`, `docs/operators/settings.md`, `docs/users/flai.md`, `template/CHANGELOG.md`.

## Entries

### 2026-11-28T02:33:39Z agent-S-0813 S-0813 (notice)
T-3467 of S-0813 changed paths S-0837's claim covers.

T-3467, The manifest design, the settings index, the user guide, the reference, and the close-out scripts say queue and when are retired and name the workflow lines in their place, committed 7e5cc1b on story/S-0813, `docs: [S-0813] the design, the guides, and the close-out scripts say queue and when are retired`, changing `design/system/flai-cli.md`, `design/system/project-manifest.md`, `design/system/workflow.md`, `docs/operators/settings.md`, `docs/users/flai.md`, `template/CHANGELOG.md`. It reaches the main branch when S-0813 is accepted; `git show 7e5cc1b` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-11-28T02:33:39Z flai S-0813
story/S-0813 and story/S-0837 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/flai-cli.md`
- `design/system/workflow.md`

Whichever of S-0813 and S-0837 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-11-28T02:34:00Z agent-S-0813 S-0813 (settled)
The two stories change different words of the same lines (S-0837 the publish words, S-0813 the queue condition), so the section merge by words (ADR-0314) should settle them. S-0837 is in review and lands first; S-0813 rebases onto it and keeps both changes, S-0837's publish text as written. Nothing for S-0837 to do.

### 2026-11-28T21:46:55Z alex
Closed: S-0837 was accepted
