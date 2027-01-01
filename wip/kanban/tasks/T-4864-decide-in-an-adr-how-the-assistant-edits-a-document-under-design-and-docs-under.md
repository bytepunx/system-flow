---
id: T-4864
type: task
nature: remediation
title: Decide in an ADR how the assistant edits a document under design and docs, under which permission, and which files stay closed
status: in-progress
parent: S-1131
owner: alex
created: 2026-12-31T23:53:21Z
updated: 2027-01-01T01:44:54Z
transitions:
  - to: ready
    at: 2027-01-01T01:44:53Z
    by: agent-S-1131
  - to: in-progress
    at: 2027-01-01T01:44:54Z
    by: agent-S-1131
stream: S-1131
tags: [flai]
touches: [design/adrs/README.md]
---
# T-4864 Decide in an ADR how the assistant edits a document under design and docs, under which permission, and which files stay closed

## Work

The assistant has no way of its own to change a design document. It has no file tool. Its role file grants none of `flai doc save`, `flai file save`, and `flai adr`. `run_commands` lets its shell write most files under `design/`, but leaves them uncommitted and unchecked, and refuses code whose text names a closed file such as `system-flow.yaml`, which many design documents do.

Read the plan's thread on S-1131 first: the operator's answer there settles the scope. Then record the decision with `flai adr new`, refining ADR-0380, ADR-0382, and ADR-0023. The planner recommends:

- **The permission.** `roles.assistant.permissions.edit_documents`, off by default, the assistant's alone, on always or allowed for one message.
- **What it opens.** `flai doc save`, `flai file save`, and `flai adr new`, `accept`, and `topics`, on the main checkout. Each checks the result, and commits its own paths.
- **Where.** A file under the design or docs folder the manifest names, held by a condition the role file names, such as `under-documents`.
- **What stays closed.** The design folder's `workflows/`, which holds its permissions and the board and which only a story changes. The `wip/` folder. A story's worktree, so no `--story` and no `--commit`. What flai refuses every editor stays refused too: an accepted ADR's words, and issue files.
- **New documents.** `flai doc save` with no hash creates a markdown file that is absent, as `flai file save` does for other files (ADR-0164).
- **File tools.** `Edit` and `Write` stay closed, since they skip the check, the hash, and the commit.

It waits for no task.

## Done when

- The ADR is accepted, says what the permission opens and what stays closed with the reason for each, and gives the alternatives refused.
- It follows the operator's answers on the plan's thread, and cites the thread.
- `design/adrs/README.md` lists it, and `flai check --strict` is clean.

## Notes
