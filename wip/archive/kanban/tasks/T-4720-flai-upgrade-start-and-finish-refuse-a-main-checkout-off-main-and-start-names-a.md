---
id: T-4720
type: task
nature: remediation
title: flai upgrade start and finish refuse a main checkout off main, and start names a branch in the way of the upgrade's branch
status: done
parent: S-1095
owner: alex
created: 2026-12-30T12:57:12Z
updated: 2026-12-30T13:37:44Z
transitions:
  - to: ready
    at: 2026-12-30T13:19:50Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T13:19:51Z
    by: system-flow
  - to: done
    at: 2026-12-30T13:37:43Z
    by: agent-S-1095
stream: S-1095
tags: [cli]
touches: [flai/internal/upgrade/session.go, flai/internal/upgrade/session_test.go, flai/internal/upgrade/finish.go, flai/internal/upgrade/finish_test.go, flai/cmd/upgrade_session.go, flai/cmd/upgrade_session_test.go, docs/users/flai-reference.md, design/adrs/0418-a-template-upgrade-session-starts-and-finishes-only-on-the-project-s-main.md, design/adrs/README.md]
after: [T-4719]
usage:
  source: log
  seconds: 1072
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 195
      output: 6667
      cache_read: 962807
      cache_write: 61684
      cost: 0.8153
---
# T-4720 flai upgrade start and finish refuse a main checkout off main, and start names a branch in the way of the upgrade's branch

## Work

After T-4719, whose check it calls. This is the fix of both faults of I-0510.

1. **Start refuses a checkout off main.** `newUpgradeStartCmd` in `flai/cmd/upgrade_session.go` makes the check right after `sessionMain`, before it resolves a version. On a leftover upgrade branch the lock is that branch's, so a later check could answer "already at template" instead. `upgrade.Start` makes the check too, before `refuseDirty`, so no other caller passes it by. On main, HEAD is main's head commit, as ADR-0398 §1 says, so the `git rev-parse HEAD` that follows is right as it is.
2. **Start names a branch in the way.** git cannot make `template-upgrade/v<to>` while a branch `template-upgrade` exists, or any branch below `template-upgrade/v<to>/`. Look for both before `git worktree add`, and refuse naming each branch found and `git branch -m <branch> <new name>`, which keeps its commits. The new name must not lie in the way either, such as `old-template-upgrade`. The check for the upgrade's own branch, left by a lost session, stays as it is.
3. **Both at once.** In I-0510 the checkout was on the branch in the way. When both faults hold, one refusal names both, main first, so the operator does not meet the second only after settling the first. Say there that renaming the branch alone is not enough.
4. **Finish refuses a checkout off main.** `finishMainBranch` in `finish.go` answers whatever branch is checked out, so a checkout moved during a session would take the upgrade on that branch. Make it use the same check, before anything is committed in the worktree. The session stays open.

A refusal changes nothing: no branch, no worktree, no state folder, no session. Give the refusals in the `Long` help of `start` and `finish`, and write the reference again with `make flai-reference`.

The dashboard needs no change: `upgrade.start` and `upgrade.finish` run these commands and answer their refusal.

## Done when

- A test reproduces I-0510's case: the main checkout is on `template-upgrade` with a commit main lacks. Start refuses, names the branch, main, and the rename, never shows git's "cannot lock ref", and leaves no branch, worktree, or session. Back on main with the branch renamed, start opens a session whose `start_commit` is main's head and whose worktree lacks that commit.
- Tests cover the other failures: a checkout on another branch with nothing in the way, a detached HEAD, on main with `template-upgrade` in the way, a branch below `template-upgrade/v<to>/`, and a git command that fails while start looks, whose error is returned.
- A command test shows the refusal of a checkout off main comes before "already at template".
- A finish on a checkout moved off main refuses, commits and merges nothing, and keeps the session. The same finish lands once the checkout is back on main.
- `flai test` passes on the files, and so does `flai test --suite integration-changed` on them: the tests that use real git skip under `-short`, and no close-out runs them.

## Notes
