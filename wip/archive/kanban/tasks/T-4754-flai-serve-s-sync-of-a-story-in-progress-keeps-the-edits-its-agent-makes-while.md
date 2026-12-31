---
id: T-4754
type: task
nature: remediation
title: flai serve's sync of a story in progress keeps the edits its agent makes while the sync runs
status: done
parent: S-1102
owner: alex
created: 2026-12-30T13:38:09Z
updated: 2026-12-31T12:13:34Z
transitions:
  - to: ready
    at: 2026-12-31T11:25:58Z
    by: agent-S-1102
  - to: in-progress
    at: 2026-12-31T11:25:59Z
    by: agent-S-1102
  - to: done
    at: 2026-12-31T12:13:34Z
    by: agent-S-1102
stream: S-1102
tags: [cli]
touches: [flai/internal/serve/landsync.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, flai/internal/serve/landsync_edits.go, flai/internal/serve/landsync_edits_test.go]
usage:
  source: log
  seconds: 2855
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 129
      output: 17621
      cache_read: 1609434
      cache_write: 227885
      cost: 1.9383
---
# T-4754 flai serve's sync of a story in progress keeps the edits its agent makes while the sync runs

## Work

Settles the last observation of I-0520's instance, which it adds after the three cases. Waits for no task. T-4752's ADR records the decision.

- `landSyncPass.run` aborts a sync that stopped. `git rebase --abort` resets every tracked file, so an edit the story's agent made since the pass found the worktree clean is lost. ADR-0401's Consequences say the race costs no work, which holds only for an edit made before the sync's own check.
- Before the abort, take the diff between the index and the worktree for the tracked files outside the conflicting paths, binary files included. Only the agent can have made it. After the abort, apply it to the worktree. Apply the diff, not the files' whole contents: the agent edited a file as it stood in the middle of the rebase, which may hold main's lines.
- A file whose diff does not apply over the branch's own version stays as the branch has it. Keep the agent's edit to it as a patch file under the story's folder in `.flai-cache`, and name that file.
- When the diff cannot be taken or kept, do not abort: leave the rebase waiting, and say so in the notice, as the pass does today for an abort that failed.
- Name the files put back, and any patch kept, in the sync's notice, through `SyncNotice.Why`, and in the journal, so that the agent looks at them.
- An edit to a path in conflict cannot be told from git's own conflict text and is still lost. The notice names those paths today. Let the ADR state this limit.

## Done when

- A test reproduces the loss with real git: a file outside the conflict is edited after the sync stops and before the abort, and holds the edit afterwards, with the branch at its old head and no rebase waiting.
- Tests cover a file the agent deleted, and a file main changed too, whose edit comes back without main's lines.
- Tests cover an edit that does not apply after the abort, whose patch is kept and named while the other files get theirs back, and a diff that cannot be taken or kept, where nothing is aborted and the notice says why.
- The tests of a sync stopped with no edit pass unchanged, the notice's words included.
- `flai test` passes on the changed paths.

## Notes
