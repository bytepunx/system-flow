---
id: T-4613
type: task
nature: remediation
title: The sync notice and the journal give git's reason when git stops a landing's sync with no path in conflict
status: done
parent: S-1076
owner: alex
created: 2026-12-29T00:48:09Z
updated: 2026-12-29T02:24:57Z
transitions:
  - to: ready
    at: 2026-12-29T01:34:14Z
    by: agent-S-1076
  - to: in-progress
    at: 2026-12-29T01:34:21Z
    by: agent-S-1076
  - to: done
    at: 2026-12-29T02:24:57Z
    by: agent-S-1076
stream: S-1076
tags: [cli]
touches: [flai/internal/serve/landsync.go, flai/internal/serve/landsync_test.go, flai/internal/itemedit/notice.go, flai/internal/itemedit/notice_test.go, design/system/flai-cli.md, docs/users/flai.md, flai/internal/storygit/sync.go, flai/internal/storygit/sync_test.go, flai/cmd/branch.go]
after: [T-4612]
usage:
  source: log
  seconds: 3036
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 490
      output: 31934
      cache_read: 8385417
      cache_write: 255482
      cost: 4.0121
---
# T-4613 The sync notice and the journal give git's reason when git stops a landing's sync with no path in conflict

## Work

`landSyncPass.run` in `flai/internal/serve/landsync.go` records `SyncStopped` for every rebase left waiting. When git stopped it for a reason other than a conflict, `storygit.Conflicts` lists no path, and both `landSyncSaid` (the journal) and `SyncNotice.Summary` in `flai/internal/itemedit/notice.go` (the agent's notice) say it "stopped on conflicts in" nothing.

`flai stream sync` already says why: a stop with no path in conflict is `storygit.StopGitError`, and the command prints "the rebase onto main stopped with no path in conflict; git said: ..." (I-0272). Carry that reason:

- Take git's words from the sync's output when the rebase waits with no path in conflict. Check what the real command prints there, its report and its closing log line, before choosing what to read. `landSyncLast` alone may pick the log line.
- Keep the reason in the notice in a field of its own. `why` with `stopped` already means that the rebase could not be aborted, and both can be true at once.
- Have the notice and the journal say that git stopped the sync with no path in conflict, and what git said. When the output gives no reason, say that git gave none. Never name conflicts with no path to name.
- Have the notice tell the agent what to do: the next sync meets the same stop until git's reason is cleared.

A notice written before this change has no such field: it must still read, and say no more than it knows.

Tests: a landing whose sync git stops with no conflict. A lab repository with `commit.gpgsign true` and a `gpg.program` that fails gives such a stop on any host, whatever its identity; `runGit` passes its own `commit.gpgsign=false`. `streamSync` in `resolvejob_test.go` prints only the conflicts, so the test's fake answer must print what the real command does.

Describe it in `design/system/flai-cli.md` § The close-out job, the item "The notice", and in `docs/users/flai.md`, the paragraph on `flai serve` syncing a story in progress.

It waits for T-4612, which changes `landSyncLab` in the same test file.

## Done when

- A test shows the notice and the journal give git's words when git stops the sync with no conflict, that the rebase is aborted, and that the branch is as it was. It fails without the change.
- Tests cover a stop with no reason in the output, and one that also could not be aborted.
- A stop on conflicts reads as it did, naming its paths.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1076. The story's criterion 4 allows an issue in place of the fix. The plan takes the fix, since the reason is already in the sync's output. If it proves larger than this, record the issue with `flai issue new` and say so in the narrative.
