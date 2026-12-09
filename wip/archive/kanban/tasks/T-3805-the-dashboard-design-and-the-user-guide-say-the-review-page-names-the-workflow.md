---
id: T-3805
type: task
nature: remediation
title: The dashboard design and the user guide say the review page names the workflow file and that only the operator accepts it
status: done
parent: S-0898
owner: alex
created: 2026-12-09T00:32:46Z
updated: 2026-12-09T00:46:01Z
transitions:
  - to: ready
    at: 2026-12-09T00:45:40Z
    by: agent-S-0898
  - to: in-progress
    at: 2026-12-09T00:45:41Z
    by: agent-S-0898
  - to: done
    at: 2026-12-09T00:46:01Z
    by: agent-S-0898
stream: S-0898
tags: [docs, flaiover]
touches: [design/system/flaiover-dashboard.md, docs/users/flaiover.md]
after: [T-3802]
usage:
  source: log
  seconds: 20
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 5
      output: 835
      cache_read: 490895
      cache_write: 17856
      cost: 0.2577
---
# T-3805 The dashboard design and the user guide say the review page names the workflow file and that only the operator accepts it

## Work

In `design/system/flaiover-dashboard.md`, in the `/review/:id` row, rewrite the sentence on the `accept-protected` box. The box shows when the preview's `operator_only` is set: the branch changes a path Claude Code protects (ADR-0106), the workflow file (ADR-0301 §7), or both. It lists `workflow_file` and then the `protected` files. In the `GET /api/items/:id/acceptance` row, add `workflow_file` to the fields the preview gives.

In `docs/users/flaiover.md`, in the review page's **What blocks acceptance** paragraph, say that the same box appears when the branch changes the workflow file, `design/workflows/board.md`. Only the operator accepts such a story; the orchestrator and the merge queue never do. Read the file in the diff before you accept, since it is code every move runs. Link ADR-0301.

Write each behaviour in its own sentence, in the present tense, naming no story in backlog or ready.

It waits on T-3802 because it describes what that task builds: the condition the box shows on and the order of its list.

## Done when

- Both rows of `design/system/flaiover-dashboard.md` and the paragraph of `docs/users/flaiover.md` describe the box as T-3802 built it.
- `flai test` on the two files passes the markdown lint, and `flai check --strict` passes.

## Notes
