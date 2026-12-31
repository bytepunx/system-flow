---
id: T-4753
type: task
nature: remediation
title: flai serve starts the story's agent again for a later stop written on its open Rebase stopped thread
status: done
parent: S-1102
owner: alex
created: 2026-12-30T13:38:03Z
updated: 2026-12-31T12:13:03Z
transitions:
  - to: ready
    at: 2026-12-31T11:25:58Z
    by: agent-S-1102
  - to: in-progress
    at: 2026-12-31T11:25:58Z
    by: agent-S-1102
  - to: done
    at: 2026-12-31T12:13:03Z
    by: agent-S-1102
stream: S-1102
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/thread_sendback.go, flai/internal/threads/owner.go, flai/internal/threads/threads.go, flai/internal/threads/waiverask_test.go]
usage:
  source: log
  seconds: 2825
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 165
      output: 22551
      cache_read: 2059682
      cache_write: 291637
      cost: 2.4805
---
# T-4753 flai serve starts the story's agent again for a later stop written on its open Rebase stopped thread

## Work

Settles I-0520's second case. Waits for no task: it keeps what ADR-0401 §3 decided and changes no file another task of its layer changes.

- `OpenRebaseStopped` writes a second stop as a reply by `flai` on the thread still open. `startRebaseStopped` compares the agent's last run with the thread's creation, so a run started between the two stops is taken to have been told of both.
- Judge by the newest stop instead: the time of the newest entry by `storygit.SentBackAuthor` on the thread, which its creation is while there is one entry. One helper gives it to `startRebaseStopped` and to `resolveRebaseStopped`, so that a close-out from before the newest stop does not resolve the thread.
- Start the agent for a later stop only while a rebase still waits in the story's worktree. A run that was live as the stop was written may have settled it before it ended.
- Keep the rest as it is: one start per stop, in the last run's session, with no automatic restart spent, and none for a run the operator stopped, a story blocked by hand, or an agent that runs elsewhere.

## Done when

- A test reproduces the second case: the agent is started on the first stop and its run ends worked, a second stop is written on the same thread with a rebase waiting, and the next look starts the agent once more on that thread. A look after that run ends starts nothing.
- Tests cover a run live as the second stop is written: it is not started beside, it is started once the run has ended with the rebase still waiting, and it is not started when that run settled the stop.
- Tests cover a reply by anyone but `flai` on the thread, which counts as no stop, and a worktree git cannot read, which starts and resolves nothing.
- A test shows that a close-out that passed before the second stop does not resolve the thread, and one that passes after it does.
- `flai test` passes on the changed paths.

## Notes
