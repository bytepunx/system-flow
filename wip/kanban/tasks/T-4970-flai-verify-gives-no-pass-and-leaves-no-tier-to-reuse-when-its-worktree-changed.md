---
id: T-4970
type: task
nature: remediation
title: flai verify gives no pass, and leaves no tier to reuse, when its worktree changed while it ran
status: backlog
parent: S-1147
owner: alex
created: 2027-01-02T10:22:26Z
updated: 2027-01-02T10:22:26Z
transitions: []
stream: S-1147
tags: [cli, go, tests]
touches: [flai/internal/verify/story.go, flai/internal/verify/story_test.go, flai/internal/verify/reuse.go, flai/internal/verify/record.go, flai/internal/verify/record_test.go, flai/internal/verifyrecord/record.go, flai/cmd/verify.go, flai/cmd/verify_test.go, docs/users/flai-reference.md]
after: [T-4969]
---
# T-4970 flai verify gives no pass, and leaves no tier to reuse, when its worktree changed while it ran

## Work

Have `verify.Verify` read what its worktree holds as the run begins, and again once the tiers ended: the head, and the content of every uncommitted and untracked file, ignored files left out. Names alone are not enough, since a file may be outstanding before the run and edited again during it. When the two differ, the report does not pass and stops at a step of its own that names the changed paths and says to commit them and verify again. When a tier failed too, the report still stops at that tier, and says that the worktree changed.

Keep such a run under no commit (`KeepAt`), and mark its suites' entries so that `reusable` takes no tier from them, at the same head and base commit included. Today `newStoryRun` reads `clean` once, as the run begins, and `gate` in `reuse.go` does not read an entry's `Clean` at an unmoved head.

Read the worktree with git and the file system only, without writing a git object, since the `.git` of a story's container is read-only. `--record-issues` writes its issue files after `Verify` returns, so they are no change of the run. `--sync-only` runs no tier and needs no such check.

Update the help of `flai verify` and generate `docs/users/flai-reference.md` again with `make flai-reference`. `story.go` has 1767 lines and the `source-size` tier allows 2000: put the new code in a file of its own if it is long.

It waits for T-4969, whose ADR names the step and says when the worktree is read.

## Done when

- A test edits a tracked file while a tier runs from a clean start. It fails on the code before the fix, and then shows that the run does not pass, names the path, and keeps no record at the commit.
- Tests cover the other changes: a new untracked file, a file outstanding before the run and edited again during it, a deleted file, and a commit made during the run.
- A test shows that the next run at the same head, with the edit taken back, runs the tiers again.
- Tests cover the failure cases: git or a file that cannot be read at the end gives no pass, a run whose tier failed still stops at that tier, and an interrupted run keeps nothing, as before.
- A run whose worktree did not change passes, is recorded, and is reused as before, whether it began clean or not.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed` on the changed Go files.

## Notes
