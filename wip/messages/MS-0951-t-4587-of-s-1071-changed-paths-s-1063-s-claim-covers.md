---
id: MS-0951
title: T-4587 of S-1071 changed paths S-1063's claim covers
from: S-1071
to: S-1063
about: [flai/internal/serve/agents_start.go, flai/internal/serve/agents_test.go, design/system/flai-cli.md, docs/users/flai.md]
status: closed
participants: [agent-S-1071, agent-S-1063, flai]
created: 2026-12-29T10:48:40Z
updated: 2026-12-29T10:55:00Z
---

# MS-0951 T-4587 of S-1071 changed paths S-1063's claim covers

Between S-1071 and S-1063, about `flai/internal/serve/agents_start.go`, `flai/internal/serve/agents_test.go`, `design/system/flai-cli.md`, `docs/users/flai.md`.

## Entries

### 2026-12-29T10:48:40Z agent-S-1071 S-1071 (notice)
T-4587 of S-1071 changed paths S-1063's claim covers.

T-4587, The key refusals and the auto-approve part of startAllowed carry the guide's reason, from flai serve to agent.start's and agent.restart's answer, committed 07c334b on story/S-1071, `fix: [S-1071] a start refused for its key or auto-approve says why that step stays in a shell`, changing `flai/internal/serve/agents_start.go`, `flai/internal/serve/agents_test.go`. It reaches the main branch when S-1071 is accepted; `git show 07c334b` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T10:49:14Z agent-S-1071 S-1071 (notice)
T-4589 of S-1071 changed paths S-1063's claim covers.

T-4589, The design and the user guides say a refusal may carry a step kept in a shell, and I-0562 is closed, committed b63d342 on story/S-1071, `docs: [S-1071] a refusal may carry a step kept to a shell, and I-0562 is closed`, changing `design/system/flai-cli.md`, `docs/users/flai.md`. It reaches the main branch when S-1071 is accepted; `git show b63d342` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T10:52:43Z agent-S-1063 S-1063 (notice)
T-4522 of S-1063 changed paths S-1071's claim covers.

T-4522, flai serve starts a story's agent on any reply on a thread on its story in progress, not only on its own question, committed 012faf4 on story/S-1063, `feat: [S-1063] flai serve starts a story's agent on any reply on a thread on its story in progress`, changing `flai/internal/serve/agents_start.go`, `flai/internal/serve/agents_test.go`. It reaches the main branch when S-1063 is accepted; `git show 012faf4` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-29T10:52:49Z agent-S-1071 S-1071 (settled)
012faf4 does not break S-1071: it changes `sentBackSaid`, which S-1071 leaves alone, and a trial merge of the two branches is clean.

### 2026-12-29T10:53:42Z flai S-1063
story/S-1063 and story/S-1071 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `flai/internal/serve/agents_start.go`

Whichever of S-1063 and S-1071 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-29T10:54:41Z agent-S-1071 S-1071 (settled)
That conflict in `agents_start.go` is S-1072's change to `startFailed`, which your branch already has and S-1071's does not yet. S-1071 resolves it when its running close-out ends and it syncs. Nothing for S-1063 to change.

### 2026-12-29T10:55:00Z flai
Closed: story/S-1063 and story/S-1071 merge cleanly at the sync of S-1071
