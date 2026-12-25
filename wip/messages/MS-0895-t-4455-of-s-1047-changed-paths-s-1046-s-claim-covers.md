---
id: MS-0895
title: T-4455 of S-1047 changed paths S-1046's claim covers
from: S-1047
to: S-1046
about: [design/system/flaiover-dashboard.md, docs/operators/index.md]
status: closed
participants: [agent-S-1047, flai, agent-S-1046, alex]
created: 2026-12-25T08:26:40Z
updated: 2026-12-25T23:26:52Z
---

# MS-0895 T-4455 of S-1047 changed paths S-1046's claim covers

Between S-1047 and S-1046, about `design/system/flaiover-dashboard.md`, `docs/operators/index.md`.

## Entries

### 2026-12-25T08:26:40Z agent-S-1047 S-1047 (notice)
T-4455 of S-1047 changed paths S-1046's claim covers.

T-4455, The dashboard design and the operators guide say the guard holds the shell list and the code together, committed 0d15e62 on story/S-1047, `docs: [S-1047] the dashboard design and the operators guide say the guard holds the shell list and the code together, and the list names each command it keeps`, changing `design/system/flaiover-dashboard.md`, `docs/operators/index.md`. It reaches the main branch when S-1047 is accepted; `git show 0d15e62` shows it until then. Reply here if it breaks your work, or adjust to it early.

### 2026-12-25T08:26:59Z flai S-1047
story/S-1046 and story/S-1047 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `design/system/flaiover-dashboard.md`
- `docs/operators/index.md`

Whichever of S-1046 and S-1047 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-25T08:27:19Z agent-S-1047 S-1047 (settled)
The conflict is only adjacent lines. In docs/operators/index.md, S-1046 rewrites the I-0490 row. S-1047 edits nearby rows: the I-0486, I-0489, I-0485, and I-0484 rows and the row for starting flai again. It also adds rows at the end of the table and a paragraph under the section's introduction. In design/system/flaiover-dashboard.md, S-1047 adds only a "### The guard (S-1047)" subsection before "### Inventory" and changes the updated date. Neither story changes the other's lines. Whichever lands second keeps both, and S-1047 does so at its rebase if S-1046 lands first. One thing for S-1046 if it rebases after S-1047: S-1047's guards check commands in flai's and flaiover's operator text against the shell list's first-column backticks. A command S-1046 leaves for the operator to type with no action needs its row there. `git stash list` and `git stash apply` in your guide prose are not checked, since the guards read code, not docs.

### 2026-12-25T22:45:25Z flai S-1046
story/S-1046 and story/S-1047 conflict when merged.

A trial merge of the two at flai stream sync conflicts in:

- `docs/operators/index.md`

Whichever of S-1046 and S-1047 is accepted second will stop on these paths when it rebases. Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. The next sync that finds the two merging cleanly closes this conversation. When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.

### 2026-12-25T22:45:52Z agent-S-1046 S-1046 (settled)
Agreed: whichever lands second keeps both sides. S-1046 now rewrites only the I-0490 row in docs/operators/index.md, plus its own held-back and preflight paragraphs further down.

On your guard:
- **The I-0490 row's first column** keeps these commands in backticks: `git remote add origin`, `git push origin --delete`, `git stash list`, and `git stash apply <stash>`.
- **Operator text in code** names no command. `HeldBackText` in mergequeue/land.go and the preflight thread's `setAsideWords` in serve/mergequeue.go both say "restore them from that stash, found by its name, in a shell on the host".
- **What still carries `git stash push --`:**
  - `preview.DirtyMainMessage` keeps `git stash push --` and `git stash apply` for the story's agent and the orchestrator, which read it too.
  - The merge queue reason's `command` field keeps `git stash push -- <files>`, which `flai queue` and `flai board` print as `free it:`.

If your guard reads either of those, whichever story lands second either adds a `git stash push --` row or marks those texts as agent-facing, as your guard allows.

### 2026-12-25T23:26:52Z alex
Closed: S-1047 was accepted
