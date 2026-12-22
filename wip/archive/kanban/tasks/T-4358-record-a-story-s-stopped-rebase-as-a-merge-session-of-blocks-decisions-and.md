---
id: T-4358
type: task
nature: feature
title: Record a story's stopped rebase as a merge session of blocks, decisions, and conversations under .flai-cache/merge
status: done
parent: S-1027
owner: alex
created: 2026-12-22T12:52:38Z
updated: 2026-12-22T14:29:56Z
transitions:
  - to: ready
    at: 2026-12-22T13:58:10Z
    by: agent-S-1027
  - to: in-progress
    at: 2026-12-22T13:58:10Z
    by: agent-S-1027
  - to: done
    at: 2026-12-22T14:29:56Z
    by: agent-S-1027
stream: S-1027
tags: [cli]
touches: [flai/internal/upgrade/rebase.go, flai/internal/upgrade/rebase_test.go, flai/internal/upgrade/session.go, flai/internal/upgrade/blocks.go, flai/internal/upgrade/resolve.go, flai/internal/upgrade/approve.go]
usage:
  source: log
  seconds: 1906
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 462
      output: 29361
      cache_read: 6156087
      cache_write: 218540
      cost: 3.0273
---
# T-4358 Record a story's stopped rebase as a merge session of blocks, decisions, and conversations under .flai-cache/merge

## Work

S-1027 criterion 2, as TH-1567 decided: the session model for a story's rebase merge, reusing ADR-0398's model in `flai/internal/upgrade`.

- Add `flai/internal/upgrade/rebase.go`. From a story worktree whose rebase stopped on conflicts, it records a rebase merge under `.flai-cache/merge/S-nnnn/` in the main checkout. For each conflicting path it keeps the base, main, and story copies, taken from index stages 1, 2, and 3. It also records the story, its worktree, its branch, main's commit, and the replayed commit.
- Class the blocks with the same three-way classing `StartBlocks` and `BlockHash` use, so that a block's number never changes while the worktree's file is rewritten. Generalise `session.go`, `blocks.go`, `resolve.go`, and `approve.go` over where a session keeps its state, an upgrade's or a story's. Do not copy them: `Resolve`, `Say`, `Conversation`, `Restore`, and `ApproveBlock` take either.
- Approval B: when a decision leaves a file with every block merged and none open, approve the file at once. An open block waits for the operator.
- Add a call that tells whether every file is approved. Add one that stages the approved files with `git add` in the story's worktree, so that `storygit`'s resume path (ADR-0294) continues the rebase. A later stop in the same rebase opens a new round. The session is moved under a `finished/` folder once the rebase completes or is aborted.
- The template upgrade session's behaviour and its `session.json` format stay as they are.

## Done when

- Tests show a stopped rebase recorded with its three copies and its blocks, and a file approved at once when all its blocks are merged.
- Tests show a file held while one block is open, and the files staged once all are approved, so that the rebase continues.
- Tests show a second stop opening a new round.
- The existing upgrade tests pass unchanged, and `flai test` on `flai/internal/upgrade` passes.

## Notes
