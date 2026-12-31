---
id: T-4755
type: task
nature: remediation
title: A close-out asked for while a rebase waits for the story's agent continues the rebase on the host, so an agent in a container can settle its stop
status: done
parent: S-1102
owner: alex
created: 2026-12-30T13:38:29Z
updated: 2026-12-31T13:03:16Z
transitions:
  - to: ready
    at: 2026-12-31T12:13:44Z
    by: agent-S-1102
  - to: in-progress
    at: 2026-12-31T12:13:44Z
    by: agent-S-1102
  - to: done
    at: 2026-12-31T13:03:16Z
    by: agent-S-1102
stream: S-1102
tags: [cli]
touches: [flai/internal/serve/verifyjob.go, flai/internal/serve/resolvejob.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/mcpserver/verify.go, design/adrs/0428-a-rebase-stop-of-a-story-waiting-before-the-validating-lane-always-has-one-who.md, flai/internal/closeout/closeout.go, flai/internal/serve/closeoutcontinue.go, flai/internal/serve/closeoutcontinue_test.go]
after: [T-4752]
usage:
  source: log
  seconds: 2972
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 477
      output: 65116
      cache_read: 5947365
      cache_write: 842107
      cost: 7.1626
---
# T-4755 A close-out asked for while a rebase waits for the story's agent continues the rebase on the host, so an agent in a container can settle its stop

## Work

Settles I-0520's third case. Waits for T-4752, whose ADR decides this and whose change to `branchRebase.rebase` it builds on.

In a story's container the main checkout's `.git` is read-only, so `git add` of new content fails and `flai stream sync` refuses. `task_done` syncs on the host, but a story in review has no open task. The agent is left with the MCP tool `verify`, whose close-out stops at the unfinished rebase.

- In `verifyPass.answer`, take a close-out request as a rebase and resolve when the story waits before the lane, a rebase waits in its worktree, and its thread `Rebase stopped: S-nnnn` is open. Do this before the verify record is asked. It holds for an agent on the host too.
- For such a request alone, have the job stage the stop on the host before its sync: each unmerged path with no conflict marker left in it, a deleted one included. The request is the agent's word that it settled them. A rebase and resolve that `flai` or the operator asks for stages nothing.
- When a marker is left, stage nothing and leave the rebase with the agent. The job ends `stopped` at its rebase, and its entry on the thread names each path that still has one.
- A later stop goes where the job sends any: to the merger while it can run, else back to the agent on the thread, which T-4753 starts it on.
- In `flai/internal/harness/harness.go`, give the prompt of a story that stays a form for the container: resolve each path, leave no conflict marker, run neither `git add` nor `flai stream sync`, call `verify`, which continues the rebase and closes the story out on the host, and wait for its `verified` event. When that event says the job stopped at the rebase, read the thread and settle the next stop. To send the story back, use `item_move`.
- Say the same of a container in `RebaseStoppedText`, in one sentence, and in the MCP tool's description in `flai/internal/mcpserver/verify.go`.

## Done when

- A test reproduces the third case for a story on the container harness: the stop is resolved on disk and not staged, `verify` is asked, the host stages the paths and continues the rebase, the close-out runs in the container, the story stays in review, and the thread is resolved.
- Tests cover a marker left in one of two paths, where neither is staged and the thread names it, a deleted path, and a second stop after the first is continued.
- Tests cover a `git add` that fails, where the job ends `stopped` with git's words and the rebase still waits, and git pointers the container changed, which refuse as they do today.
- Tests cover the requests that stay as they are: a close-out of a story in progress with a rebase waiting, one of a story in review with no rebase waiting, and the operator's rebase and resolve, which stages nothing.
- The prompt's test shows the container form names no command that refuses there, and the host form unchanged.
- `flai test` passes on the changed paths.

## Notes
