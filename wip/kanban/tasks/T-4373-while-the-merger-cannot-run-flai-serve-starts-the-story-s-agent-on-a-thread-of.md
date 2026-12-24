---
id: T-4373
type: task
nature: improvement
title: While the merger cannot run, flai serve starts the story's agent on a thread of its own for a conflicted rebase, with the story kept in review
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:38:46Z
updated: 2026-12-23T05:06:30Z
transitions:
  - to: ready
    at: 2026-12-23T04:44:05Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T04:44:06Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T05:06:30Z
    by: agent-S-1029
stream: S-1029
tags: [cli]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/kinds.go, flai/internal/serve/kinds_test.go, flai/internal/harness/harness.go, flai/internal/serve/agents_start.go, flai/internal/serve/verifyjob.go]
after: [T-4371]
usage:
  source: log
  seconds: 1344
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 515
      output: 57426
      cache_read: 12286325
      cache_write: 445244
      cost: 6.0008
---
# T-4373 While the merger cannot run, flai serve starts the story's agent on a thread of its own for a conflicted rebase, with the story kept in review

## Work

Criterion 3, the fallback half. It waits for T-4371, which keeps a conflicted story in review and adds the lane's hold that this task's story waits under. Both tasks change `resolvejob.go`.

- While the merger cannot run (no `rebase-merge` action, or the merger's agent disabled), the resolve job today aborts the rebase and sends the story back through `finishAborted` and `sendBack`. Keep the story in review instead. Leave the rebase as the ADR from T-4369 says, waiting in the worktree or aborted, and open a thread on the story for its agent naming the conflicting paths. This is a thread of the story's own, not one to the operator.
- In `flai/internal/serve/agents_restart.go`, every send-back start (`startAcceptSentBack`, `startSentBack`, and the rest) gates on `isActive` (`kinds.go`), so none starts an agent for a story in review. Add a start for this thread that accepts a story of the `waiting` kind, as `resolveAcceptSentBack` already handles waiting states. Resolve the thread once the agent's fix has passed its close-out.
- The story's agent resolves the paths, syncs, and asks for its close-out while the story stays in review. Check that `flai stream sync`, `task_done`, and the verify job accept a story in review. Where one refuses, note it and widen the touches.
- The lane's hold from T-4371 keeps the story out of the lane until the close-out passes.

## Done when

- A resolve-job test with the merger off shows a conflicted rebase leaves the story in review and opens one thread on it for its agent, and nothing to the operator.
- An `agents_restart_test.go` test shows flai serve starting the story's agent on that thread with the story in review, and resolving the thread once a close-out passes at the fixed head.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1029.
