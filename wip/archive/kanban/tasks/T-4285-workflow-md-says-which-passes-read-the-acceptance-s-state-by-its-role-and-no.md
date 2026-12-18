---
id: T-4285
type: task
nature: improvement
title: workflow.md says which passes read the acceptance's state by its role, and no comparison with workitem.Review is left
status: done
parent: S-1011
owner: alex
created: 2026-12-18T00:13:15Z
updated: 2026-12-18T19:09:05Z
transitions:
  - to: ready
    at: 2026-12-18T19:08:38Z
    by: agent-S-1011
  - to: in-progress
    at: 2026-12-18T19:08:38Z
    by: agent-S-1011
  - to: done
    at: 2026-12-18T19:09:05Z
    by: agent-S-1011
stream: S-1011
tags: [cli]
touches: [design/system/workflow.md]
after: [T-4282, T-4283, T-4284]
usage:
  source: log
  seconds: 27
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 238
      output: 13333
      cache_read: 2782712
      cache_write: 153243
      cost: 1.7047
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 15718
          cache_write: 568
          cost: 0.006
---
# T-4285 workflow.md says which passes read the acceptance's state by its role, and no comparison with workitem.Review is left

## Work

- Run the grep of T-4281 again. Nothing outside `flai/internal/workitem` and tests compares a story's status with `workitem.Review` to decide what to rebase, resolve, verify, send back, or wake the orchestrator for (criterion 1). Fix any comparison that is left in the task that owns its file, or say in the narrative why it decides none of those.
- In `design/system/workflow.md` § What waits on an acceptance (S-0296), add a paragraph of its own after S-0743's, so that S-1012's and S-1013's changes to that section merge beside it. Say that the rebase and resolve, its auto-trigger, its stop, `flai accept --resolve` and the MCP `resolve`, the orchestrator's built-in triggers, and the agent image lookup read the state the transition with the `accept` effect leaves from, through `flai/internal/workflow/review.go`. Say that a story in a waiting state before it is not rebased, resolved, or re-verified while it waits, and that on the baseline each acts as before. Name no story still in the backlog or ready (`docs.unstarted-story`).
- Run the whole of `flai test` on the story's changed paths, on the baseline and with this repository's `design/workflows/board.md`, and check that every existing test passes unchanged (criterion 3).

It waits for T-4282, T-4283, and T-4284: the paragraph describes what they built, and the grep and the test run check their work together.

## Done when

- The grep lists no comparison that decides what to rebase, resolve, verify, send back, or wake the orchestrator for.
- The paragraph is in `workflow.md`, and the markdown lint passes on it.
- `flai test` on the story's changed paths passes with every existing test unchanged.

## Notes
