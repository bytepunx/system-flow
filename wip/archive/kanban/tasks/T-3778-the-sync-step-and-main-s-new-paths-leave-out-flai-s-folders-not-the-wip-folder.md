---
id: T-3778
type: task
nature: improvement
title: The sync step and main's new paths leave out flai's folders, not the wip folder alone, with a test that reproduces I-0444
status: done
parent: S-0888
owner: alex
created: 2026-12-08T08:59:01Z
updated: 2026-12-08T09:35:37Z
transitions:
  - to: ready
    at: 2026-12-08T09:08:19Z
    by: agent-S-0888
  - to: in-progress
    at: 2026-12-08T09:08:19Z
    by: agent-S-0888
  - to: done
    at: 2026-12-08T09:35:36Z
    by: agent-S-0888
stream: S-0888
tags: [verify, cli]
touches: [flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/storygit/committed.go, flai/cmd/verify_test.go, flai/internal/storygit/committed_test.go, flai/internal/verify/asacceptance_reuse_test.go]
after: [T-3776]
usage:
  source: log
  seconds: 1637
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 1367
      output: 46785
      cache_read: 9818342
      cache_write: 339636
      cost: 4.9634
---
# T-3778 The sync step and main's new paths leave out flai's folders, not the wip folder alone, with a test that reproduces I-0444

## Work

It waits for T-3776, whose ADR decides which folders are left out. Build part 1 as that ADR has it.

The places that leave out the `wip` folder alone today, in `flai/internal/verify`:

- `storyRun.sync` in `story.go`: ADR-0135's pass-over, its message "which change paths outside wip/", and its note.
- `outsideWip` in `story.go`: main's new paths for the reuse across a rebase (ADR-0156 §2), called from `gate`.
- `MainPathsSince` in `story.go`, which `mainPathsSinceVerify` in `behindmain.go` calls with the wip prefix for the acceptance's `verify_behind_main`.

Make each leave out every one of flai's folders, from one function: `storygit.FlaiFolders` and `storygit.InFolders` in `flai/internal/storygit/committed.go` (ADR-0284). `verify` imports `storygit` already. `FlaiFolders` reads the raw `Layout["wip"]`, while `wipPrefix` reads `WipDir()`. Make the two agree, in `FlaiFolders` or at the call, so that a project that renames its folders gets the same answer from both. Keep every path the branch changes itself, as `outsideWip` and the sync step keep a `wip` path both sides change. Name the folders in the messages in place of "outside wip/".

Tests in `story_test.go` and `behindmain_test.go`:

- One that reproduces I-0444: a branch with a passing report, then a commit on main that changes only a `design/digest/` entry. `--sync-only` passes with its note, and a full run reuses every tier with no "run again from here".
- The same for `design/analysis/` and `design/issues/`. A `design/issues/` path the branch changes too still stops the sync step.
- Update the tests that name "outside wip/" in their messages, such as `TestVerifySyncPassesOverCommitsThatChangeOnlyWipPathsTheBranchDoesNotChange` and `TestSyncOnlyPassesOverWipCommitsOnMainDuringACloseOut`, and `TestVerifySyncOnlyPassesOverWipCommitsAndStoresNoReport` in `flai/cmd/verify_test.go` if its text changes.

## Done when

- A commit on main that changes only flai's folders, none of whose paths the branch changes, neither fails the sync step nor sends back a tier, and the acceptance's `verify_behind_main` sends nothing back for it.
- The test that reproduces I-0444 fails before the change and passes after it.
- `flai test` passes on the changed paths.

## Notes
